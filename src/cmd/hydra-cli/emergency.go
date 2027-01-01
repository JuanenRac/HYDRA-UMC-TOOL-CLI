// =============================================================================
// HYDRA-UMC-TOOL-CLI - Stopping robots: cmd/hydra-cli/emergency.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0-or-later - see LICENSE
// =============================================================================
// `stop <robot>...` is the stop command of the server (POST /api/robot/:id/command with "stop"), which the
// server lets through even when another account reserved the robot: a stop is never blocked by a
// reservation. `stop-all` is the global stop of the server (POST /api/stop-all): every robot, whoever
// reserved it, and every valve and pump off. Because it reaches robots of other people it asks for
// --yes; `stop` is the safe direction for one robot and asks for nothing.
//
// Neither is an emergency stop in the sense of a safety standard: both are software commands that need
// the server, the network and a login. The physical E-STOP of the cell is what stops a machine.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

// stopRequest is what `stop` understood of its arguments. A stop is the safe direction, so what does not decide which robot of
// which server is stopped never keeps it from being sent: it is reported afterwards.
type stopRequest struct {
	targetArgs   []string // --server, --config and a usable --timeout, for resolveTarget
	controllerID string
	jsonOutput   bool
	robots       []int
	ignored      []string // what was not understood
}

func parseStopArgs(args []string) stopRequest {
	var request stopRequest
	seen := map[int]bool{}
	flagID, flagIDGiven := "", false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json":
			request.jsonOutput = true
		case "--server", "--config":
			// left to resolveTarget: a server that is not clear must stop the command
			request.targetArgs = append(request.targetArgs, arg)
			if i+1 < len(args) {
				request.targetArgs = append(request.targetArgs, args[i+1])
				i++
			}
		case "--timeout":
			value := ""
			if i+1 < len(args) {
				value = args[i+1]
				i++
			}
			if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 && seconds <= 3600 {
				request.targetArgs = append(request.targetArgs, arg, value)
			} else {
				request.ignored = append(request.ignored, strings.TrimSpace(arg+" "+value))
			}
		case "--controller-id":
			flagIDGiven = true
			if i+1 < len(args) {
				flagID = args[i+1]
				i++
			}
		default:
			id, err := parseRobotID(arg)
			if err != nil {
				request.ignored = append(request.ignored, arg)
				continue
			}
			if !seen[id] {
				seen[id] = true
				request.robots = append(request.robots, id)
			}
		}
	}
	controllerID, err := resolveControllerID(flagID)
	if err != nil || (flagIDGiven && flagID == "") {
		request.ignored = append(request.ignored, "the controller id (--controller-id or "+controllerEnv+")")
		controllerID = defaultControllerID()
	}
	request.controllerID = controllerID
	return request
}

// cmdStop implements `hydra-cli stop <robot>... [--controller-id ID]`.
func cmdStop(w io.Writer, args []string) error {
	request := parseStopArgs(args)
	server, timeout, rest, err := resolveTarget(request.targetArgs)
	if err != nil {
		return err
	}
	if len(rest) != 0 || len(request.robots) == 0 {
		return newCliError(ExitUsageError, errors.New("usage: hydra-cli stop <robotId>... [--controller-id ID]"))
	}
	client := newClient(timeout)
	var failure error
	for _, robotID := range request.robots {
		// every robot is tried: one that cannot be stopped must not leave the others moving
		if err := stopRobot(w, &client, server, request, robotID); err != nil {
			fmt.Fprintf(os.Stderr, "hydra-cli stop: robot %d: %v\n", robotID, err)
			if failure == nil {
				failure = err
			}
		}
	}
	if len(request.ignored) > 0 {
		sent := "the stop was sent"
		if failure != nil {
			sent = "the stop was tried"
		}
		problem := fmt.Errorf("%s, but this was not understood and was ignored: %s", sent, printable(strings.Join(request.ignored, ", ")))
		if failure == nil {
			return newCliError(ExitUsageError, problem)
		}
		fmt.Fprintf(os.Stderr, "hydra-cli stop: warning: %v\n", problem)
	}
	return failure
}

func stopRobot(w io.Writer, client *http.Client, server string, request stopRequest, robotID int) error {
	resp, err := sendAuthenticated(client, server, http.MethodPost, fmt.Sprintf("/api/robot/%d/command", robotID),
		map[string]any{"command": "stop", "controllerId": request.controllerID}, request.controllerID)
	if err != nil {
		return err
	}
	if !okStatus(resp.Status) {
		return refusalError("Stop", resp)
	}
	if request.jsonOutput {
		return writeJSONResult(w, "stop", true, map[string]any{"robot": robotID, "revision": revisionOrNil(resp)})
	}
	fmt.Fprintf(w, "Stop sent to robot %d.\n", robotID)
	printRevision(w, resp)
	return nil
}

// stopAllRobot is one robot in the answer of POST /api/stop-all.
type stopAllRobot struct {
	RobotID    int    `json:"robotId"`
	Name       string `json:"name"`
	Stopped    bool   `json:"stopped"`
	ValvesOff  int    `json:"valvesOff"`
	PumpsOff   int    `json:"pumpsOff"`
	ReservedBy string `json:"reservedBy"`
	Error      string `json:"error"`
}

// cmdStopAll implements `hydra-cli stop-all --yes [--json]`.
func cmdStopAll(w io.Writer, args []string) error {
	server, timeout, controllerID, rest, err := parseControlArgs(args)
	if err != nil {
		return err
	}
	confirmed, rest := takeSwitch(rest, "--yes")
	jsonOutput, rest := takeSwitch(rest, "--json")
	if err := rejectExtraArgs("stop-all", rest); err != nil {
		return err
	}
	if !confirmed {
		return newCliError(ExitUsageError, errors.New("stop-all stops EVERY robot of the server, whoever reserved it, and switches every valve and pump off: add --yes to confirm (nothing was sent)"))
	}
	client := newClient(timeout)
	resp, err := sendAuthenticated(&client, server, http.MethodPost, "/api/stop-all", map[string]any{}, controllerID)
	if err != nil {
		return err
	}
	if !okStatus(resp.Status) {
		return refusalError("Stopping every robot", resp)
	}
	var answer struct {
		Success      bool           `json:"success"`
		StoppedCount int            `json:"stoppedCount"`
		FailedCount  int            `json:"failedCount"`
		Persisted    bool           `json:"persisted"`
		Robots       []stopAllRobot `json:"robots"`
	}
	if err := json.Unmarshal(resp.Body, &answer); err != nil {
		return newCliError(ExitServerError, fmt.Errorf("unexpected answer to the global stop: %w", err))
	}
	if jsonOutput {
		fmt.Fprintln(w, string(resp.Body))
	} else {
		fmt.Fprintf(w, "Global stop: %d robot(s) stopped, %d failed.\n", answer.StoppedCount, answer.FailedCount)
		if len(answer.Robots) > 0 {
			table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
			fmt.Fprintln(table, "ROBOT\tNAME\tSTOPPED\tVALVES OFF\tPUMPS OFF\tRESERVED BY")
			for _, robot := range answer.Robots {
				stopped := "yes"
				if !robot.Stopped {
					stopped = "NO " + printable(robot.Error)
				}
				fmt.Fprintf(table, "%d\t%s\t%s\t%d\t%d\t%s\n", robot.RobotID, printable(robot.Name), stopped, robot.ValvesOff, robot.PumpsOff, dash(printable(robot.ReservedBy)))
			}
			if err := table.Flush(); err != nil {
				return err
			}
		}
		if !answer.Persisted {
			fmt.Fprintln(w, "Warning: the settings could not be saved; the stop is applied in memory and was broadcast.")
		}
		fmt.Fprintln(w, "The global stop stays on, also after a restart of the server, until an administrator releases it: hydra-cli stop-all-release --yes")
	}
	if answer.FailedCount > 0 || !answer.Success {
		return newCliError(ExitServerError, fmt.Errorf("%d robot(s) could not be stopped", answer.FailedCount))
	}
	return nil
}

// cmdStopAllRelease implements `hydra-cli stop-all-release --yes [--json]`: it lifts the global stop (POST /api/stop-all/release,
// administrators only). It lets robots of every account move again, so it asks for --yes.
func cmdStopAllRelease(w io.Writer, args []string) error {
	server, timeout, controllerID, rest, err := parseControlArgs(args)
	if err != nil {
		return err
	}
	confirmed, rest := takeSwitch(rest, "--yes")
	jsonOutput, rest := takeSwitch(rest, "--json")
	if err := rejectExtraArgs("stop-all-release", rest); err != nil {
		return err
	}
	if !confirmed {
		return newCliError(ExitUsageError, errors.New("stop-all-release lifts the global stop of the server, so every robot can be commanded again: check the cell and add --yes to confirm (nothing was sent)"))
	}
	client := newClient(timeout)
	resp, err := sendAuthenticated(&client, server, http.MethodPost, "/api/stop-all/release", map[string]any{}, controllerID)
	if err != nil {
		return err
	}
	if resp.code() == "release-failed" {
		return newCliError(ExitServerError, fmt.Errorf("the global stop could not be released and the server stays stopped (%s)", resp.detail()))
	}
	if resp.Status == http.StatusNotFound {
		return newCliError(ExitServerError, errors.New("this server has no way to release the global stop (an older version)"))
	}
	if !okStatus(resp.Status) {
		return refusalError("Releasing the global stop", resp)
	}
	var answer struct {
		Success   bool `json:"success"`
		Announced bool `json:"announced"`
	}
	if err := json.Unmarshal(resp.Body, &answer); err != nil || !answer.Success {
		return newCliError(ExitServerError, errors.New("the server did not confirm the release of the global stop"))
	}
	if jsonOutput {
		return writeJSONResult(w, "stop-all-release", true, map[string]any{"announced": answer.Announced})
	}
	fmt.Fprintln(w, "The global stop is released.")
	if !answer.Announced {
		fmt.Fprintln(w, "Warning: the server could not announce the release to the rest of the cell; parts of it may still hold the stop.")
	}
	return nil
}

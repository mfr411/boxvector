package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/mfr411/boxvector/pkg/fleet"
)

var (
	flListen string
	flData   string
	flAuth   string
	agURL    string
	agToken  string
	agFile   string
)

func init() {
	fleetCmd.Flags().StringVar(&flListen, "listen", "127.0.0.1:8195", "listen address (put a TLS reverse proxy in front)")
	fleetCmd.PersistentFlags().StringVar(&flData, "data", "/var/lib/boxvector-fleet", "data directory (state, releases)")
	fleetCmd.PersistentFlags().StringVar(&flAuth, "auth-file", "/etc/boxvector-fleet/users", "admin users file (user:bcrypt)")
	fleetCmd.AddCommand(fleetPasswdCmd)
	agentEnrollCmd.Flags().StringVar(&agURL, "url", "https://monitor.boxvector.co", "fleet server URL (https only)")
	agentEnrollCmd.Flags().StringVar(&agToken, "token", "", "enroll token")
	agentCmd.PersistentFlags().StringVar(&agFile, "agent-file", fleet.AgentFile, "agent identity file")
	agentCmd.AddCommand(agentEnrollCmd, agentRunCmd)
	rootCmd.AddCommand(fleetCmd, agentCmd)
}

var fleetCmd = &cobra.Command{
	Use:   "fleet",
	Short: "Run the fleet server (heartbeats and patching)",
	Run: func(cmd *cobra.Command, args []string) {
		s, err := fleet.NewServer(flData, flAuth)
		if err != nil {
			log.Fatal(err)
		}
		srv := &http.Server{Addr: flListen, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 5 * time.Minute, WriteTimeout: 10 * time.Minute, IdleTimeout: 2 * time.Minute}
		log.Infof("boxvector fleet on %s (data %s)", flListen, flData)
		log.Fatal(srv.ListenAndServe())
	},
}

var fleetPasswdCmd = &cobra.Command{
	Use:   "passwd <user>",
	Short: "Create a fleet admin or change its password",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		b, err := readPassword()
		if err != nil || len(b) < 10 {
			log.Fatal("password must be at least 10 characters")
		}
		_ = os.MkdirAll("/etc/boxvector-fleet", 0o750)
		if err := fleet.SetPassword(flAuth, args[0], string(b)); err != nil {
			log.Fatal(err)
		}
		fmt.Println("saved")
	},
}

// readPassword prompts on a tty, but also accepts a pipe so `echo pw | boxvector fleet passwd u` works.
func readPassword() ([]byte, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprint(os.Stderr, "Password: ")
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		return b, err
	}
	b, err := io.ReadAll(os.Stdin)
	return []byte(strings.TrimSpace(string(b))), err
}

var agentCmd = &cobra.Command{Use: "agent", Short: "Heartbeat agent for the fleet server"}

var agentEnrollCmd = &cobra.Command{
	Use:   "enroll",
	Short: "Register this device with the fleet server",
	Run: func(cmd *cobra.Command, args []string) {
		if agToken == "" {
			log.Fatal("--token is required")
		}
		if err := fleet.Enroll(agURL, agToken, agFile); err != nil {
			log.Fatalf("enroll failed: %s", err)
		}
		fmt.Println("enrolled; identity saved to", agFile)
	},
}

var agentRunCmd = &cobra.Command{
	Use:   "run",
	Short: "Send heartbeats and apply approved patches",
	Run: func(cmd *cobra.Command, args []string) {
		c, err := fleet.LoadAgent(agFile)
		if err != nil {
			log.Fatal(err)
		}
		fleet.RunAgent(c, version, configFile)
	},
}

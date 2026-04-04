//go:build e2e
// +build e2e

package e2e

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/machinology/mach-k8s-devenv-controller/test/utils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("DevEnvironment Controller", func() {
	BeforeEach(func() {
		By("installing CRDs")
		cmd := exec.Command("make", "install")
		_, err := utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Failed to install CRDs")

		By("deploying the controller")
		cmd = exec.Command("make", "deploy", fmt.Sprintf("IMG=%s", projectImage))
		_, err = utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Failed to deploy controller")

		By("waiting for controller to be ready")
		cmd = exec.Command("kubectl", "wait",
			"--for=condition=available",
			"--timeout=120s",
			"deployment/mach-k8s-devenv-controller-controller-manager",
			"-n", "mach-k8s-devenv-controller-system")
		_, err = utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Controller deployment not ready")
	})

	AfterEach(func() {
		By("cleaning up test resources")
		cmd := exec.Command("kubectl", "delete", "devenvironment", "--all", "-n", "default")
		_, _ = utils.Run(cmd)

		By("undeploying the controller")
		cmd = exec.Command("make", "undeploy")
		_, _ = utils.Run(cmd)

		By("uninstalling CRDs")
		cmd = exec.Command("make", "uninstall")
		_, _ = utils.Run(cmd)
	})

	Context("When creating a DevEnvironment", func() {
		It("Should create a Pod with the correct Nix command", func() {
			By("creating a DevEnvironment resource")
			cmd := exec.Command("kubectl", "apply", "-f", "-")
			cmd.Stdin = strings.NewReader(`
apiVersion: dev.machinology.dev/v1alpha1
kind: DevEnvironment
metadata:
  name: test-project
  namespace: default
spec:
  repository: "git+https://github.com/nixos/nixpkgs"
`)
			_, err := utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred(), "Failed to create DevEnvironment")

			By("waiting for pod to be created")
			Eventually(func() error {
				cmd := exec.Command("kubectl", "get", "pod", "test-project-pod", "-n", "default")
				_, err := utils.Run(cmd)
				return err
			}, time.Second*30, time.Second*2).Should(Succeed())

			By("verifying pod has correct command")
			cmd = exec.Command("kubectl", "get", "pod", "test-project-pod", "-n", "default", "-o", "jsonpath={.spec.containers[0].command}")
			output, err := utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(output)).To(ContainSubstring("nix"))
			Expect(string(output)).To(ContainSubstring("develop"))
			Expect(string(output)).To(ContainSubstring("git+https://github.com/nixos/nixpkgs"))
		})
	})
})

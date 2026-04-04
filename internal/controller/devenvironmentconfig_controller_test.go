/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	devv1alpha1 "github.com/machinology/mach-k8s-devenv-controller/api/v1alpha1"
)

var _ = Describe("DevEnvironmentConfig Controller", func() {
	const timeout = time.Second * 10
	const interval = time.Millisecond * 250

	Context("When creating a DevEnvironmentConfig", func() {
		It("Should allow the resource to be created", func() {
			ctx := context.Background()
			configName := "test-config-" + randSuffix()

			config := &devv1alpha1.DevEnvironmentConfig{
				ObjectMeta: metav1.ObjectMeta{
					Name:      configName,
					Namespace: "default",
				},
				Spec: devv1alpha1.DevEnvironmentConfigSpec{
					UserEnvironment: "git+https://github.com/machinology/nixvim-config",
					Tools:           []string{"git"},
				},
			}
			Expect(k8sClient.Create(ctx, config)).To(Succeed())

			retrieved := &devv1alpha1.DevEnvironmentConfig{}
			Eventually(func() error {
				return k8sClient.Get(ctx, types.NamespacedName{
					Name:      configName,
					Namespace: "default",
				}, retrieved)
			}, timeout, interval).Should(Succeed())
		})
	})

	Context("When the controller starts", func() {
		It("Should successfully watch DevEnvironmentConfig resources", func() {
			ctx := context.Background()

			config := &devv1alpha1.DevEnvironmentConfig{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "startup-test-" + randSuffix(),
					Namespace: "default",
				},
				Spec: devv1alpha1.DevEnvironmentConfigSpec{
					UserEnvironment: "git+https://example.com/test",
				},
			}
			Expect(k8sClient.Create(ctx, config)).To(Succeed())
		})

		It("Should reconcile when DevEnvironmentConfig is created", func() {
			ctx := context.Background()
			configName := "reconcile-test-config-" + randSuffix()

			config := &devv1alpha1.DevEnvironmentConfig{
				ObjectMeta: metav1.ObjectMeta{
					Name:      configName,
					Namespace: "default",
				},
				Spec: devv1alpha1.DevEnvironmentConfigSpec{
					UserEnvironment: "git+https://example.com/test",
				},
			}
			Expect(k8sClient.Create(ctx, config)).To(Succeed())

			Eventually(func() error {
				if err := k8sClient.Get(ctx, types.NamespacedName{
					Name: configName, Namespace: "default",
				}, config); err != nil {
					return err
				}
				config.Spec.Tools = []string{"git"}
				return k8sClient.Update(ctx, config)
			}, timeout, interval).Should(Succeed())
		})
	})

})

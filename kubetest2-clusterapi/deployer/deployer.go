/*
Copyright 2026 The Kubernetes Authors.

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

package deployer

import (
	"fmt"

	"github.com/octago/sflags/gen/gpflag"
	"github.com/spf13/pflag"
	"k8s.io/klog/v2"
	"sigs.k8s.io/kubetest2/pkg/types"
)

// Name is the name of this provider as used by kubetest2
const Name = "clusterapi"

var GitTag string

type deployer struct{}

// assert that deployer implements types.Deployer
var _ types.Deployer = &deployer{}

// New implements deployer.New for clusterapi
func New(opts types.Options) (types.Deployer, *pflag.FlagSet) {
	d := &deployer{}

	flagSet, err := gpflag.Parse(d)
	if err != nil {
		klog.Fatalf("couldn't parse flagset for deployer struct: %s", err)
	}

	return d, flagSet
}

// assert that New implements types.NewDeployer
var _ types.NewDeployer = New

func (d *deployer) Provider() string {
	return Name
}

func (d *deployer) Version() string {
	return GitTag
}

func (d *deployer) Kubeconfig() (string, error) {
	// need to take a kubeconf from the flags, but which one?
	// should this return the kubeconfig to the mgmt cluster or the created cluster?
	return "", fmt.Errorf("not implemented yet")
}

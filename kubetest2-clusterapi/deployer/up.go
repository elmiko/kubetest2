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

import "fmt"

// IsUp should return true if a test cluster is successfully provisioned
func (d *deployer) IsUp() (up bool, err error) {
	return false, nil
}

// Up should provision a new cluster for testing
func (d *deployer) Up() error {
	return fmt.Errorf("not implemented")
}

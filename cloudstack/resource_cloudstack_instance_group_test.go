//
// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.
//

package cloudstack

import (
	"fmt"
	"testing"

	"github.com/apache/cloudstack-go/v2/cloudstack"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccCloudStackInstanceGroup_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCloudStackInstanceGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudStackInstanceGroup_basic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudStackInstanceGroupExists("cloudstack_instance_group.foo"),
					resource.TestCheckResourceAttr(
						"cloudstack_instance_group.foo", "name", "terraform-group"),
				),
			},
		},
	})
}

func TestAccCloudStackInstanceGroup_update(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCloudStackInstanceGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudStackInstanceGroup_basic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudStackInstanceGroupExists("cloudstack_instance_group.foo"),
					resource.TestCheckResourceAttr(
						"cloudstack_instance_group.foo", "name", "terraform-group"),
				),
			},
			{
				Config: testAccCloudStackInstanceGroup_renamed,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudStackInstanceGroupExists("cloudstack_instance_group.foo"),
					resource.TestCheckResourceAttr(
						"cloudstack_instance_group.foo", "name", "terraform-group-renamed"),
				),
			},
		},
	})
}

func TestAccCloudStackInstanceGroup_import(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCloudStackInstanceGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudStackInstanceGroup_basic,
			},
			{
				ResourceName:      "cloudstack_instance_group.foo",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckCloudStackInstanceGroupExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No instance group ID is set")
		}

		cs := testAccProvider.Meta().(*cloudstack.CloudStackClient)
		ig, _, err := cs.VMGroup.GetInstanceGroupByID(rs.Primary.ID)
		if err != nil {
			return err
		}

		if ig.Id != rs.Primary.ID {
			return fmt.Errorf("Instance group not found")
		}

		return nil
	}
}

func testAccCheckCloudStackInstanceGroupDestroy(s *terraform.State) error {
	cs := testAccProvider.Meta().(*cloudstack.CloudStackClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "cloudstack_instance_group" {
			continue
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No instance group ID is set")
		}

		_, _, err := cs.VMGroup.GetInstanceGroupByID(rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("Instance group %s still exists", rs.Primary.ID)
		}
	}

	return nil
}

const testAccCloudStackInstanceGroup_basic = `
resource "cloudstack_instance_group" "foo" {
  name = "terraform-group"
}`

const testAccCloudStackInstanceGroup_renamed = `
resource "cloudstack_instance_group" "foo" {
  name = "terraform-group-renamed"
}`

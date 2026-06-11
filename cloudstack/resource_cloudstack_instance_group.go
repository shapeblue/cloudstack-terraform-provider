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
	"log"
	"strings"

	"github.com/apache/cloudstack-go/v2/cloudstack"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceCloudStackInstanceGroup() *schema.Resource {
	return &schema.Resource{
		Create: resourceCloudStackInstanceGroupCreate,
		Read:   resourceCloudStackInstanceGroupRead,
		Update: resourceCloudStackInstanceGroupUpdate,
		Delete: resourceCloudStackInstanceGroupDelete,
		Importer: &schema.ResourceImporter{
			State: importStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},

			"project": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
		},
	}
}

func resourceCloudStackInstanceGroupCreate(d *schema.ResourceData, meta interface{}) error {
	cs := meta.(*cloudstack.CloudStackClient)

	name := d.Get("name").(string)

	// Create a new parameter struct
	p := cs.VMGroup.NewCreateInstanceGroupParams(name)

	// If there is a project supplied, we retrieve and set the project id
	if err := setProjectid(p, cs, d); err != nil {
		return err
	}

	log.Printf("[DEBUG] Creating instance group %s", name)
	r, err := cs.VMGroup.CreateInstanceGroup(p)
	if err != nil {
		return err
	}

	log.Printf("[DEBUG] Instance group %s successfully created", name)
	d.SetId(r.Id)

	return resourceCloudStackInstanceGroupRead(d, meta)
}

func resourceCloudStackInstanceGroupRead(d *schema.ResourceData, meta interface{}) error {
	cs := meta.(*cloudstack.CloudStackClient)

	log.Printf("[DEBUG] Retrieving instance group %s", d.Get("name").(string))

	// Get the instance group details
	ig, count, err := cs.VMGroup.GetInstanceGroupByID(
		d.Id(),
		cloudstack.WithProject(d.Get("project").(string)),
	)
	if err != nil {
		if count == 0 {
			log.Printf("[DEBUG] Instance group %s does no longer exist", d.Get("name").(string))
			d.SetId("")
			return nil
		}

		return err
	}

	d.Set("name", ig.Name)
	setValueOrID(d, "project", ig.Project, ig.Projectid)

	return nil
}

func resourceCloudStackInstanceGroupUpdate(d *schema.ResourceData, meta interface{}) error {
	cs := meta.(*cloudstack.CloudStackClient)

	if d.HasChange("name") {
		name := d.Get("name").(string)

		// Create a new parameter struct
		p := cs.VMGroup.NewUpdateInstanceGroupParams(d.Id())
		p.SetName(name)

		log.Printf("[DEBUG] Updating instance group %s", d.Id())
		_, err := cs.VMGroup.UpdateInstanceGroup(p)
		if err != nil {
			return fmt.Errorf("Error updating instance group: %s", err)
		}
	}

	return resourceCloudStackInstanceGroupRead(d, meta)
}

func resourceCloudStackInstanceGroupDelete(d *schema.ResourceData, meta interface{}) error {
	cs := meta.(*cloudstack.CloudStackClient)

	// Create a new parameter struct
	p := cs.VMGroup.NewDeleteInstanceGroupParams(d.Id())

	// Delete the instance group
	_, err := cs.VMGroup.DeleteInstanceGroup(p)
	if err != nil {
		// This is a very poor way to be told the ID does no longer exist :(
		if strings.Contains(err.Error(), fmt.Sprintf(
			"Invalid parameter id value=%s due to incorrect long value format, "+
				"or entity does not exist", d.Id())) {
			return nil
		}

		return fmt.Errorf("Error deleting instance group: %s", err)
	}

	return nil
}

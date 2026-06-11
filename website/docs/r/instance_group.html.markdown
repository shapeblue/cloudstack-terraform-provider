---
layout: "cloudstack"
page_title: "CloudStack: cloudstack_instance_group"
sidebar_current: "docs-cloudstack-resource-instance-group"
description: |-
  Creates an instance group.
---

# cloudstack_instance_group

Creates an instance group. Instance groups are a simple way to organize
instances; an instance joins a group by setting its `group` argument to the
group's name.

## Example Usage

```hcl
resource "cloudstack_instance_group" "web" {
  name = "web-servers"
}

resource "cloudstack_instance" "web" {
  name             = "web-01"
  group            = cloudstack_instance_group.web.name
  service_offering = "small"
  network_id       = cloudstack_network.default.id
  template         = "CentOS 7.0"
  zone             = "zone-01"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) The name of the instance group.

* `project` - (Optional) The name or ID of the project to create this instance
    group in. Changing this forces a new resource to be created.

## Attributes Reference

The following attributes are exported:

* `id` - The id of the instance group.
* `name` - The name of the instance group.

## Import

Instance groups can be imported; use `<INSTANCE GROUP ID>` as the import ID. For
example:

```shell
terraform import cloudstack_instance_group.web 6226ea4d-9cbe-4cc9-b30c-b9532146da5b
```

When importing into a project you need to prefix the import ID with the project name:

```shell
terraform import cloudstack_instance_group.web my-project/6226ea4d-9cbe-4cc9-b30c-b9532146da5b
```

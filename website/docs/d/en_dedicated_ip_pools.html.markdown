---
subcategory: 'Event Notifications'
layout: 'ibm'
page_title: 'IBM : ibm_en_dedicated_ip_pools'
description: |-
  List all dedicated IP pools
---

# ibm_en_dedicated_ip_pools

Provides a read-only data source for dedicated IP pools. You can then reference the fields of the data source in other resources within the same configuration using interpolation syntax.

## Example usage

```terraform
data "ibm_en_dedicated_ip_pools" "en_dedicated_ip_pools" {
  instance_id = "instance_id"
}
```

## Argument reference

Review the argument reference that you can specify for your data source.

- `instance_id` - (Required, String) Unique identifier for IBM Cloud Event Notifications instance.

## Attribute reference

In addition to all argument references listed, you can access the following attribute references after your data source is created.

- `id` - The unique identifier of the `en_dedicated_ip_pools`.

- `total_count` - (Integer) Total number of IP pools.

- `pools` - (List) List of IP pools.

  - `id` - (String) IP pool ID.

  - `name` - (String) Name of the IP pool.

  - `description` - (String) Description of the IP pool.

  - `destinations` - (List) List of destinations associated with the IP pool.

  - `ips` - (List) List of IPs in the IP pool.

  - `tags` - (List) List of tags associated with the IP pool.

  - `created_at` - (String) Created time.

  - `updated_at` - (String) Last updated time.

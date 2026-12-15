# Table: yc_compute_instances

This table shows data for YC Compute Instances.

https://cloud.yandex.ru/docs/compute/api-ref/grpc/instance_service#Instance

The primary key for this table is **id**.
The following field is used to calculate the value of `_cq_id`: **id**.

## Columns

| Name          | Type          |
| ------------- | ------------- |
|_cq_id|`uuid`|
|_cq_parent_id|`uuid`|
|cloud_id|`utf8`|
|id (PK)|`utf8`|
|folder_id|`utf8`|
|created_at|`timestamp[us, tz=UTC]`|
|name|`utf8`|
|description|`utf8`|
|labels|`json`|
|zone_id|`utf8`|
|platform_id|`utf8`|
|resources|`json`|
|status|`utf8`|
|metadata|`json`|
|boot_disk|`json`|
|secondary_disks|`json`|
|network_interfaces|`json`|
|fqdn|`utf8`|
|scheduling_policy|`json`|
|service_account_id|`utf8`|
|network_settings|`json`|
|placement_policy|`json`|
|host_group_id|`utf8`|
|host_id|`utf8`|
|filesystems|`json`|
|local_disks|`json`|
|gpu_settings|`json`|
|maintenance_policy|`utf8`|
|maintenance_grace_period|`json`|
|metadata_options|`json`|
|serial_port_settings|`json`|
|hardware_generation|`json`|
|application|`json`|
|reserved_instance_pool_id|`utf8`|
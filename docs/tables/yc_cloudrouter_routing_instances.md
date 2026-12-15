# Table: yc_cloudrouter_routing_instances

This table shows data for YC Cloudrouter Routing Instances.

https://yandex.cloud/ru/docs/cloud-router/api-ref/grpc/RoutingInstance/list#yandex.cloud.cloudrouter.v1.RoutingInstance

The primary key for this table is **id**.
The following field is used to calculate the value of `_cq_id`: **id**.

## Columns

| Name          | Type          |
| ------------- | ------------- |
|_cq_id|`uuid`|
|_cq_parent_id|`uuid`|
|cloud_id|`utf8`|
|id (PK)|`utf8`|
|name|`utf8`|
|description|`utf8`|
|folder_id|`utf8`|
|region_id|`utf8`|
|vpc_info|`json`|
|cic_private_connection_info|`json`|
|status|`utf8`|
|deletion_protection|`bool`|
|created_at|`timestamp[us, tz=UTC]`|
|labels|`json`|
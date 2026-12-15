# Table: yc_baremetal_private_cloud_connections

This table shows data for YC Baremetal Private Cloud Connections.

https://yandex.cloud/docs/baremetal/api-ref/grpc/PrivateCloudConnection/list#yandex.cloud.baremetal.v2.PrivateCloudConnection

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
|vrf_id|`utf8`|
|routing_instance_id|`utf8`|
|state|`utf8`|
|name|`utf8`|
|create_time|`timestamp[us, tz=UTC]`|
|update_time|`timestamp[us, tz=UTC]`|
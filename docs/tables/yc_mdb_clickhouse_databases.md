# Table: yc_mdb_clickhouse_databases

This table shows data for YC Managed Service for Clickhouse Databases.

https://cloud.yandex.ru/docs/managed-clickhouse/api-ref/grpc/database_service#Database1

The composite primary key for this table is (**name**, **cluster_id**).
The following fields are used to calculate the value of `_cq_id`: (**name**, **cluster_id**).
## Relations

This table depends on [yc_mdb_clickhouse_clusters](yc_mdb_clickhouse_clusters.md).

## Columns

| Name          | Type          |
| ------------- | ------------- |
|_cq_id|`uuid`|
|_cq_parent_id|`uuid`|
|name (PK)|`utf8`|
|cluster_id (PK)|`utf8`|
|engine|`utf8`|
|deletion_protection_mode|`utf8`|
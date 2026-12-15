# Table: yc_cic_partners

This table shows data for YC Interconnect Partners.

https://yandex.cloud/docs/interconnect/api-ref/grpc/Partner/list#yandex.cloud.cic.v1.Partner

The primary key for this table is **id**.
The following field is used to calculate the value of `_cq_id`: **id**.

## Columns

| Name          | Type          |
| ------------- | ------------- |
|_cq_id|`uuid`|
|_cq_parent_id|`uuid`|
|id (PK)|`utf8`|
|name|`utf8`|
|url|`utf8`|
|pop_ids|`list<item: utf8, nullable>`|
|status|`utf8`|
|max_trunk_bandwidth|`utf8`|
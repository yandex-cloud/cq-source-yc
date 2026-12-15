# Table: yc_datatransfer_endpoints

This table shows data for YC Data Transfer Endpoints.

https://yandex.cloud/ru/docs/data-transfer/api-ref/grpc/endpoint_service#Endpoint1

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
|name|`utf8`|
|description|`utf8`|
|labels|`json`|
|settings|`json`|
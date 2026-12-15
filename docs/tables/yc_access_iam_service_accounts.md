# Table: yc_access_iam_service_accounts

This table shows data for YC Access IAM Service Accounts.

https://cloud.yandex.ru/docs/iam/api-ref/grpc/service_account_service#AccessBinding

The composite primary key for this table is (**id**, **role_id**, **subject**).
The following fields are used to calculate the value of `_cq_id`: (**id**, **role_id**, **subject**).
## Relations

This table depends on [yc_iam_service_accounts](yc_iam_service_accounts.md).

## Columns

| Name          | Type          |
| ------------- | ------------- |
|_cq_id|`uuid`|
|_cq_parent_id|`uuid`|
|id (PK)|`utf8`|
|role_id (PK)|`utf8`|
|subject (PK)|`json`|
|cel_expression|`utf8`|
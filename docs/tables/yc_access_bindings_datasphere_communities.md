# Table: yc_access_bindings_datasphere_communities

This table shows data for YC Access Bindings DataSphere Communities.

The composite primary key for this table is (**id**, **role_id**, **subject**).
The following fields are used to calculate the value of `_cq_id`: (**id**, **role_id**, **subject**).
## Relations

This table depends on [yc_datasphere_communities](yc_datasphere_communities.md).

## Columns

| Name          | Type          |
| ------------- | ------------- |
|_cq_id|`uuid`|
|_cq_parent_id|`uuid`|
|id (PK)|`utf8`|
|role_id (PK)|`utf8`|
|subject (PK)|`json`|
|cel_expression|`utf8`|
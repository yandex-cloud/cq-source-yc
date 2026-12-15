# Table: yc_storage_buckets

This table shows data for YC Object Storage Buckets.

The primary key for this table is **resource_id**.
The following field is used to calculate the value of `_cq_id`: **resource_id**.

## Columns

| Name          | Type          |
| ------------- | ------------- |
|_cq_id|`uuid`|
|_cq_parent_id|`uuid`|
|cloud_id|`utf8`|
|name|`utf8`|
|folder_id|`utf8`|
|anonymous_access_flags|`json`|
|default_storage_class|`utf8`|
|versioning|`utf8`|
|max_size|`int64`|
|policy|`json`|
|acl|`json`|
|created_at|`timestamp[us, tz=UTC]`|
|cors|`json`|
|website_settings|`json`|
|lifecycle_rules|`json`|
|tags|`json`|
|object_lock|`json`|
|encryption|`json`|
|allowed_private_endpoints|`json`|
|resource_id (PK)|`utf8`|
|disabled_statickey_auth|`bool`|
|logging|`json`|
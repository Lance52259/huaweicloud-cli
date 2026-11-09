# ListResourceInstanceByTag

Querying the Resource Instance List by Tag

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{resource_type}}/resource-instances/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    **Definition**:
    Resource type.
    **Constraints**:
    N/A
    **Value range**:
     - auditInstance: audit
    **Default value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Number of records queried on each page.
    ** Restrictions**:
    Only integers greater than 0 are supported.
    **Range**:
    Greater than 0 and less than or equal to 10000
    ** Default value**:
    The default value is 1000.
  --offset
    optional    string    query    **Definition**:
    Pagination offset. The query starts from the next piece of data indexed by this parameter.
    ** Restrictions**:
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    ** Default value**:
    The default value is 0.
  --matches.[N].key
    optional    string    body    Key. Only resource_name is supported.
  --matches.[N].value
    optional    string    body    Value, which is the name of the resource to be matched.
  --not_tags.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (The character set of this parameter is not verified during search.) The key cannot be left blank or set to an empty string. Spaces are not allowed. Before verification or usage, delete the single-byte character (SBC) before and after the key.
  --not_tags.[N].values.[N]
    optional    array<string>    body    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verification and usage, delete SBC spaces before and after the value. The value can be an empty array but cannot be left blank. If **values** is left empty, it indicates any value. The values are in the OR relationship.
  --not_tags_any.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (The character set of this parameter is not verified during search.) The key cannot be left blank or set to an empty string. Spaces are not allowed. Before verification or usage, delete the single-byte character (SBC) before and after the key.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verification and usage, delete SBC spaces before and after the value. The value can be an empty array but cannot be left blank. If **values** is left empty, it indicates any value. The values are in the OR relationship.
  --sys_tags.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (The character set of this parameter is not verified during search.) The key cannot be left blank or set to an empty string. Spaces are not allowed. Before verification or usage, delete the single-byte character (SBC) before and after the key.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verification and usage, delete SBC spaces before and after the value. The value can be an empty array but cannot be left blank. If **values** is left empty, it indicates any value. The values are in the OR relationship.
  --tags.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (The character set of this parameter is not verified during search.) The key cannot be left blank or set to an empty string. Spaces are not allowed. Before verification or usage, delete the single-byte character (SBC) before and after the key.
  --tags.[N].values.[N]
    optional    array<string>    body    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verification and usage, delete SBC spaces before and after the value. The value can be an empty array but cannot be left blank. If **values** is left empty, it indicates any value. The values are in the OR relationship.
  --tags_any.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (The character set of this parameter is not verified during search.) The key cannot be left blank or set to an empty string. Spaces are not allowed. Before verification or usage, delete the single-byte character (SBC) before and after the key.
  --tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values. Each value can contain a maximum of 255 Unicode characters. Before verification and usage, delete SBC spaces before and after the value. The value can be an empty array but cannot be left blank. If **values** is left empty, it indicates any value. The values are in the OR relationship.
  --without_any_tag
    optional    boolean    body    Clusters without any tags. If this field is set to **true**, all resources without tags are queried. In this case, the **tags**, **tags_any**, **not_tags**, and **not_tags_any** fields are ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListResourceInstanceByTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListResourceInstanceByTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "resource1"
      }
    ],
    "not_tags": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "sys_tags": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListResourceInstanceByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource id
  resources.[N].resource_name
    string    Resource name, which is an empty string by default if the resource does not have a name. If the resource is an EIP, the IP address is returned.
  resources.[N].resource_detail
    object    Resource details. This field is reserved for subsequent extension, and its value defaults to an empty string.
  resources.[N].tags.[N].key
    string    Key. It can contain a maximum of 128 characters.
  resources.[N].tags.[N].value
    string    Value
  resources.[N].sys_tags.[N].key
    string    Key. It can contain a maximum of 128 characters.
  resources.[N].sys_tags.[N].value
    string    Value. Each value can contain a maximum of 255 characters.
  total_count
    integer    Specifies the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resource1",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "5aa119a8-d25b-45a7-8d1b-88e127885635"
        }
      ],
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

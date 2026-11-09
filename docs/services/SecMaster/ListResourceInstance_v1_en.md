# ListResourceInstance

This API is used to query the resource instance list by tag.

- Service: SecMaster (SecMaster)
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
    required    string    path    Resource type.
  --limit
    optional    string    query    Number of records to be queried. This parameter is not available when **action** is set to **count**. If **action** is set to **filter**, the default value is **1000**. The maximum value is **1000**, and the minimum value is **1**. The value cannot be a negative number.
  --offset
    optional    string    query    Index position. This parameter is not available when **action** is set to **count**. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. If **action** is set to **filter**, the value of **offset** is **0** by default, indicating that the query starts from the first piece of data. The **offset** value must be a number and cannot be a negative number.
  --matches.[N].key
    optional    string    body    Key. Currently, only **resource_name** is supported. Other **key** values will be available later.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters. The character set is not verified.
  --sys_tags.[N].key
    optional    string    body    Tag key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. The system does not verify the character set of **key** when searching for resources. **key** cannot be empty, an empty string, or spaces. Before using **key**, delete single-byte character (SBC) spaces before and after the value.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    The tag value list. Each value can contain a maximum of 255 Unicode characters. Before verification and usage, delete SBC spaces before and after the value.
    The value can be an empty array but cannot be left blank.
    If **values** is left empty, it indicates any value. All values of a tag key are in the OR relationship.
  --tags.[N].key
    optional    string    body    Tag key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. The system does not verify the character set of **key** when searching for resources. **key** cannot be empty, an empty string, or spaces. Before using **key**, delete single-byte character (SBC) spaces before and after the value.
  --tags.[N].values.[N]
    optional    array<string>    body    The tag value list. Each value can contain a maximum of 255 Unicode characters. Before verification and usage, delete SBC spaces before and after the value.
    The value can be an empty array but cannot be left blank.
    If **values** is left empty, it indicates any value. All values of a tag key are in the OR relationship.
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried. In this case, the **tags**, **tags_any**, **not_tags**, and **not_tags_any** fields are not required.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListResourceInstance/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListResourceInstance/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "string",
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
hcloud SecMaster ListResourceInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].tags.[N].key
    string    Key. Currently, only **resource_name** is supported. Other **key** values will be available later.
  resources.[N].tags.[N].value
    string    Value. Each value can contain a maximum of 255 Unicode characters. The character set is not verified.
  resources.[N].sys_tags.[N].key
    string    Key. Currently, only **resource_name** is supported. Other **key** values will be available later.
  resources.[N].sys_tags.[N].value
    string    Value. Each value can contain a maximum of 255 Unicode characters. The character set is not verified.
  resources.[N].resource_name
    string    Resource name.
  resources.[N].resource_detail
    object    Resource details.
  total_count
    integer    Total resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_id": "1*****************2",
      "resource_name": "resource***1"
    }
  ],
  "total_count": 100
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

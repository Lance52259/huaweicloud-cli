# ListResourcesByTag

This API is used to filter resources. TMS allows you to search for resources by tag. Query results will be displayed in a list. Up to 20 tags can be specified in parameters: tags, tags_any, not_tags, and not_tags_any.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/{{resource_type}}/resource-instances/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_type
    required    string    path    Resource type.
  --limit
    optional    integer    query    Up to how many records can be queried. This parameter is not available when the action element is set to count. If action is set to filter, the default value is 1000. The maximum value is 1,000, and the minimum value is 1.
  --offset
    optional    integer    query    Index position. This parameter is not available when the action element is set to count. If the offset element is set to N, the resource query starts from the N+1 piece of data. If action is set to filter, the value of offset is 0 by default, indicating that the query starts from the first piece of data. The offsset value must be a number and cannot be a negative number.
  --matches.[N].key
    optional    string    body    Tag key. Currently, only the resource_name is supported.
  --matches.[N].value
    optional    string    body    Tag value. A tag value can contain up to 255 Unicode characters. The character set of a tag value will not be verified by the system.
  --tags.[N].key
    optional    string    body    Tag key. A key can contain up to 128 Unicode characters and cannot be left blank. The system does not verify the character set of the key when searching for resources. The key element cannot be empty, an empty string, or spaces. Before using the key element, delete single-byte character (SBC) spaces before and after the value.
  --tags.[N].values.[N]
    optional    array<string>    body    Tag values. A key can contain up to 255 Unicode characters. Before verifying or using the value element, delete single-byte character (SBC) spaces before and after the value. The value can be an empty array but cannot be left blank. If no value is specified, any values are supported. Values are in an Or relathionship. The system does not verify the character set of bvaluesb when searching for resources, but only verifies the length.
  --without_any_tag
    optional    boolean    body    Tags to be excluded.If this parameter is set to true, all resources that do not have the specified tags will be returned. If this parameter is set to false or is not specified, it does not take effect.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListResourcesByTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListResourcesByTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "string"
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
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListResourcesByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_detail
    object    Resource details.The field is reserved for extension and defaults to an empty string.
  resources.[N].tags.[N].key
    string    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  resources.[N].tags.[N].value
    string    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
  resources.[N].resource_name
    string    Resource name. If no resource is specified, this parameter is an empty array by default. For EIP, IPs will be returned.
  total_count
    integer    The total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": "",
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
      "tags": [
        {
          "key": "key1",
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
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

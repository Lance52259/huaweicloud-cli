# ListInstancesByTags

This API is used to query the specified DB instances by tag.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Specifies the operation identifier.
      - If action is set to filter, instances are queried by tag filtering criteria.
      - If action is set to count, only the total number of records is returned.
  --limit
    optional    string    body    Specifies the number of resources to be queried.
      - If action is set to count, this parameter is not transferred.
      - If action is set to filter, the value range is from 1 to 100. If this parameter is not transferred, the first 100 DB instances are queried by default.
  --matches.[N].key
    optional    string    body    Specifies the query criteria. The value can be instance_name or instance_id, indicating that the query is based on the instance name or instance ID.
  --matches.[N].value
    optional    string    body    Specifies the name or ID of the DB instance to be matched. You can call the API for querying DB instances to obtain the DB instance name or ID. If you do not have an instance, you can call the API used for creating an instance.
  --offset
    optional    string    body    Specifies the index position. The query starts from the next piece of data indexed by this parameter.
      - If action is set to count, this parameter is not transferred.
      - If action is set to filter, this parameter must be a positive integer. The default value is 0, indicating that the query starts from the first piece of data.
  --tags.[N].key
    optional    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. key cannot be empty, an empty string, or spaces. Before using key, delete spaces of single-byte character (SBC) before and after the value.
  --tags.[N].values.[N]
    optional    array<string>    body    Lists the tag values. Each value contains a maximum of 43 Unicode characters and cannot contain spaces. Before using values, delete SBC spaces before and after the value.If the values are null, it indicates querying any value. The values are in OR relationship.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListInstancesByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListInstancesByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "filter",
    "limit": "string",
    "matches": [
      {
        "key": "instance_name",
        "value": "string"
      }
    ],
    "offset": "string",
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListInstancesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].instance_id
    string    Indicates the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  instances.[N].instance_name
    string    Indicates the DB instance name.
  instances.[N].tags.[N].key
    string    Indicates the tag key. The value contains 36 Unicode characters and cannot be blank.
    Character set: 0-9, A-Z, a-z, "_", and "-".
  instances.[N].tags.[N].value
    string    Indicates the tag value. The value contains a maximum of 43 Unicode characters and can also be an empty string.
    Character set: 0-9, A-Z, a-z, "_", "." and "-".
  total_count
    integer    Indicates the total number of queried records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": {
    "instance_id": "2acbf2223caf3bac3c33c6153423c3ccin02",
    "instance_name": "test-single",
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

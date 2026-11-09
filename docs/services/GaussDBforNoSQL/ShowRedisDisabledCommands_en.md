# ShowRedisDisabledCommands

This API is used to query disabled commands for GeminiDB Redis instances.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/instances/{{instance_id}}/disabled-commands`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Disabled type
    **Constraints**
    N/A
    **Range**
    - command
    - key
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1–50
    **Default Value**
    50
  --offset
    optional    integer    query    **Definition**
    Index position. If offset is set to N, the command information is queried from the N+1 piece of data.
    **Constraints**
    N/A
    **Range**
    >=0
    **Default Value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShowRedisDisabledCommands --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowRedisDisabledCommands --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ShowRedisDisabledCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  commands.[N]
    array<string>    This parameter is displayed when disabled_type is set to command.
  disabled_type
    string    Disabled type.
  keys.[N].commands.[N]
    array<string>    Command list.
  keys.[N].db_id
    string    Database where a key is located.
  keys.[N].key
    string    Key name.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disabled_type": "key",
  "keys": [
    {
      "commands": [
        "get"
      ],
      "db_id": "0",
      "key": "name"
    },
    {
      "commands": [
        "get",
        "set"
      ],
      "db_id": "0",
      "key": "address"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

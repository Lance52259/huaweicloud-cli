# ShowRedisBigKeys

This API is used to query big keys of a GeminiDB Redis instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/big-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --key_types.[N]
    optional    array<string>    body    **Definition**
    Big key type, which is a string list.
    **Constraints**
    N/A
    **Range**
    string, hash, zset, set, list, and stream
    **Default Value**
    N/A
  --limit
    optional    integer    body    **Definition**
    Maximum records to be queried.
    **Constraints**
    N/A
    **Range**
    1–100
    **Default Value**
    If this parameter is not transferred, the first 100 big keys are queried by default.
  --offset
    optional    integer    body    **Definition**
    Index position. If offset is set to N, the big key query starts from the N+1 piece of data.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    If this parameter is not transferred, offset is set to 0 by default, indicating that the query starts from the first big key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShowRedisBigKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowRedisBigKeys --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "key_types": [
      {}
    ],
    "limit": 0,
    "offset": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ShowRedisBigKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**
    Total number of big keys
    **Range**
    N/A
  keys.[N].db_id
    integer    **Definition**
    Database where a big key is located.
    **Range**
    N/A
  keys.[N].key_name
    string    **Definition**
    Big key name.
    **Range**
    N/A
  keys.[N].key_size
    integer    **Definition**
    Big key length.
    **Range**
    N/A
  keys.[N].key_type
    string    **Definition**
    Big key type.
    **Range**
    - exhash is also added to the value range of key_types.
    - string
    - hash
    - list
    - zset
    - set
    - exhash
    - stream
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "keys": [
    {
      "db_id": 0,
      "key_name": "a",
      "key_size": 12,
      "key_type": "String"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

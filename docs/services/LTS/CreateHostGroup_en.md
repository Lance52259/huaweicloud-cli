# CreateHostGroup

Creating a Host Group

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v3/{{project_id}}/lts/host-group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_group_name
    required    string    body    Host Group Name
  --host_group_type
    required    string    body    Host group type. windows: windows; linux: linux
  --agent_access_type
    optional    string    body    -
  --host_group_tag.[N].key
    optional    string    body    Tag Key
  --host_group_tag.[N].value
    optional    string    body    Tag Value
  --host_id_list.[N]
    optional    array<string>    body    List of host group IDs. The host type must be the same as the host group type.
  --labels.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateHostGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateHostGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_access_type": "value",
    "host_group_name": "value",
    "host_group_tag": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "host_group_type": "value",
    "host_id_list": [
      {}
    ],
    "labels": [
      {}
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
hcloud LTS CreateHostGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1635149410332,
  "host_group_id": "598c77aa-c69b-42f0-8cb8-983178ad5b38",
  "host_group_name": "devspore_app_dzhou1",
  "host_group_tag": [
    {
      "key1": "xxx",
      "value1": "xxx"
    },
    {
      "key2": "xxx",
      "value2": "xxx"
    }
  ],
  "host_group_type": "linux",
  "host_id_list": [
    "dc1dab7e-b045-4e77-bda4-914d083d1bf7",
    "xxxxx"
  ],
  "update_time": 1635149410332
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid host group id"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

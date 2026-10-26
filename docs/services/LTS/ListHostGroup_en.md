# ListHostGroup

Querying the Host Group List

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v3/{{project_id}}/lts/host-group-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --filter.host_group_name_list.[N]
    optional    array<string>    body    List of host group names.
  --filter.host_group_tag.tag_list.[N].key
    optional    string    body    Tag Key
  --filter.host_group_tag.tag_list.[N].value
    optional    string    body    Tag Value
  --filter.host_group_tag.tag_type
    optional    string    body    Indicates the tag type. The value AND indicates that the tag filtering logic is AND. The value OR indicates that the tag filtering logic is OR.
  --filter.host_group_type
    optional    string    body    Host group type. windows: windows; linux: linux
  --filter.host_name_list.[N]
    optional    array<string>    body    List of host names.
  --host_group_id_list.[N]
    optional    array<string>    body    Host group ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListHostGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListHostGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "filter": {
      "host_group_name_list": [
        {}
      ],
      "host_group_tag": {
        "tag_list": [
          {
            "key": "value",
            "value": "value"
          }
        ],
        "tag_type": "value"
      },
      "host_group_type": "value",
      "host_name_list": [
        {}
      ]
    },
    "host_group_id_list": [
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
hcloud LTS ListHostGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{\"result\":[{\"host_group_id\":\"598c77aa-c69b-42f0-8cb8-xxxx5b38\",\"host_group_name\":\"devspoxxxou1\",\"host_group_type\":\"lxxux\",\"host_id_list\":[\"dc1dab7e-b04xxxx\",\"xxxxx\"],\"host_group_tag\":[{\"key\":\"xxx\",\"value\":\"xxx\"},{\"key\":\"xxx\",\"value\":\"xxx\"}],\"create_time\":1635xx9410332,\"update_time\":163xx0332}],\"total\":1}"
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

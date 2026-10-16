# ShowAgentInfos

Querying the Agent List

- Service: AOM (AOM)
- API Version: v4
- Request: `POST /v1/uniagent-console/agent-list/all`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agent_id_list.[N]
    optional    array<string>    body    agent id  list
  --coc_cmdb_id_list.[N]
    optional    array<string>    body    cmdb id  list
  --ecs_id_list.[N]
    optional    array<string>    body    ecs id list
  --page
    optional    integer    body    page, default 1
  --page_size
    optional    integer    body    page size, default 20
```

## Examples

1. Run `hcloud AOM ShowAgentInfos/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ShowAgentInfos/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "coc_cmdb_id_list": [
      {}
    ],
    "ecs_id_list": [
      {}
    ],
    "page": 1,
    "page_size": 1
  }
}
```

```bash
hcloud AOM ShowAgentInfos/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page
    integer    page, default 1
  page_size
    integer    page size, default 20
  total_count
    integer    total size
  data_list.[N].inner_ip
    string    Machines ip
  data_list.[N].import_ip
    string    Machines ip
  data_list.[N].agent_id
    string    agent id
  data_list.[N].host_name
    string    Machines name
  data_list.[N].os_type
    string    Operating system
  data_list.[N].agent_state
    string    agent state
  data_list.[N].project_id
    string    projectId
  data_list.[N].version
    string    agent version
  data_list.[N].is_hw_cloud_host
    string    is huawei Machines
  data_list.[N].vpc_id
    string    vpc id
  data_list.[N].cmdb_id
    string    cmdb id
  data_list.[N].ecs_id
    string    ecs id
  data_list.[N].domain_id
    string    domain id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "xxxxxx",
      "agent_state": "ONLINE",
      "cmdb_id": 123456,
      "domain_id": 123456,
      "ecs_id": 123456,
      "host_name": "test0222",
      "import_ip": "1.2.3.4",
      "inner_ip": "1.2.3.4",
      "is_hw_cloud_host": false,
      "os_type": "LINUX",
      "project_id": 1234565,
      "version": "1.0.0",
      "vpc_id": null
    }
  ],
  "page": 1,
  "page_size": 1,
  "total_count": 20
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.32000003",
  "error_msg": "parameter is wrong"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AOM.32000002",
  "error_msg": "has no privilege"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

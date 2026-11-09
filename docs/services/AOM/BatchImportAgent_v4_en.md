# BatchImportAgent

batch install UniAgent

- Service: AOM (AOM)
- API Version: v4
- Request: `POST /v1/{{project_id}}/uniagent-console/mainview/batch-import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    region id. eg, cn-north-7
  --agent_import_param_list.[N].account
    required    string    body    SSH account of the host
  --agent_import_param_list.[N].inner_ip
    required    string    body    Machine IP
  --agent_import_param_list.[N].os_type
    required    string    body    Machine OS Type
  --agent_import_param_list.[N].password
    required    string    body    Machine Login Password
  --agent_import_param_list.[N].port
    required    integer    body    Machine login port. The default value is 22.
  --installer_agent_id
    required    string    body    installer agentId
  --proxy_region_id
    required    integer    body    proxy region ID, Direct connection ipunt 0
  --public_net_flag
    required    boolean    body    Public Network Access
  --version
    required    string    body    Specifies the selected agent version.
  --agent_import_param_list.[N].agent_id
    optional    string    body    Unique value of agent. This parameter needs to be transferred when data is repeatedly imported.
  --agent_import_param_list.[N].coc_cmdb_id
    optional    string    body    Unique external ID, which is used by the COC.
  --agent_import_param_list.[N].vpc_id
    optional    string    body    Specifies the ID of the VPC to which the VM belongs.
  --icagent_install_flag
    optional    boolean    body    is install icagent
  --plugin_install_base_param.domain_ak
    optional    string    body    IAM account AK, which is optional.
  --plugin_install_base_param.domain_sk
    optional    string    body    IAM account SK, which is optional.
  --plugin_install_base_param.install_version
    optional    string    body    ICAgent Version
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM BatchImportAgent/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM BatchImportAgent/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_import_param_list": [
      {
        "account": "string",
        "agent_id": "string",
        "coc_cmdb_id": "string",
        "inner_ip": "string",
        "os_type": "string",
        "password": "string",
        "port": 0,
        "vpc_id": "string"
      }
    ],
    "icagent_install_flag": true,
    "installer_agent_id": "string",
    "plugin_install_base_param": {
      "domain_ak": "string",
      "domain_sk": "string",
      "install_version": "string"
    },
    "proxy_region_id": 0,
    "public_net_flag": true,
    "version": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM BatchImportAgent/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  state
    boolean    Execution Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "state": true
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

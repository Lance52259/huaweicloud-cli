# ListClusterSecurityConfigurations

Query cluster security parameter configuration.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/security-configurations/{{configuration_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --configuration_id
    required    string    path    **Parameter Description**:
    Parameter group ID.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --limit
    optional    integer    query    **Parameter Description**:
    Number of records on each page.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    100
  --offset
    optional    integer    query    **Parameter Description**:
    Offset, which starts from 0 and equals the page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0
    **Default Value**:
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListClusterSecurityConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListClusterSecurityConfigurations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "configuration_id": "value",
    "project_id": "value"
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
hcloud DWS ListClusterSecurityConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configurations.[N].name
    string    **Parameter Description**:
    Parameter name.
    **Value Range**:
    audit_dml_state: Audit DML operation switch;
    audit_system_object: Audit DDL and other operations;
    audit_adm: Security administrator user name;
    audit_exec_status: Audit execution result;
    audit_operation_checked: Specific check items for auditing DML and other operations;
    enableSeparationOfDuty: Separation of duties switch;
    audit_user_violation: Unauthorized access operation;
    ssl: SSL switch;
    require_ssl: Whether to verify SSL;
    audit_function_exec: Audit stored procedure execution operations;
    audit_copy_exec: Record COPY operations;
    audit_resource_policy: Log retention policy;
    audit_file_remain_time: Minimum retention days under the time policy. Deprecated;
    audit_dml_state_select: Audit SELECT operations;
    security_adm: Security administrator;
    audit_dump_switch: Log dump switch;
    kernel_audit_dump_switch: Kernel log dump switch;
    audit_system_object_detail: Specific check items for auditing DDL and other operations;
  configurations.[N].value
    string    **Parameter Description**:
    Parameter value.
    **Value Range**:
    N/A.
  count
    integer    **Parameter Description**:
    Total number.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "name": "audit_dump_switch",
      "value": "0"
    },
    {
      "name": "kernel_audit_dump_switch",
      "value": "0"
    },
    {
      "name": "audit_system_object_detail",
      "value": "NODE,SEQUENCE,TEXT SEARCH,TYPE,NODE GROUP,DATA SOURCE,SERVER FOR HADOOP,WORKLOAD,TRIGGER,VIEW,TABLE,USER,SCHEMA,DATABASE"
    }
  ],
  "count": 18
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

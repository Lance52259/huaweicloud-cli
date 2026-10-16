# ShowSecurityDatasourceProtectionDiagnoseResult

This API is used to query the diagnosis result of the data source protection module.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/diagnose/datasource-protection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
```

## Examples

```bash
hcloud DataArtsStudio ShowSecurityDatasourceProtectionDiagnoseResult --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Diagnosis task ID
  scanning
    boolean    Whether a scan is in progress
  check_time
    integer    Last check time
  kerberos.result
    string    Diagnosis result.
    * NO_RISK
    * MEDIUM_RISK
    * HIGH_RISK
    * NOT_SCANNED
  kerberos.kerberos_info.[N].cluster_id
    string    Cluster ID
  kerberos.kerberos_info.[N].cluster_name
    string    Cluster name
  kerberos.kerberos_info.[N].status
    boolean    Whether Kerberos authentication is enabled. Value **true** indicates that it is enabled, and **false** indicates that it is disabled.
  public_network_access.result
    string    Diagnosis result.
    * NO_RISK
    * MEDIUM_RISK
    * HIGH_RISK
    * NOT_SCANNED
  public_network_access.public_network_info.[N].cluster_id
    string    Cluster ID
  public_network_access.public_network_info.[N].cluster_name
    string    Cluster name
  public_network_access.public_network_info.[N].status
    boolean    Whether Internet access is enabled. Value **true** indicates that it is enabled, and **false** indicates that it is disabled.
  public_network_access.public_network_info.[N].ip
    string    Internet IP address
  security_group.result
    string    Diagnosis result.
    * NO_RISK
    * MEDIUM_RISK
    * HIGH_RISK
    * NOT_SCANNED
  security_group.security_group.[N].cluster_id
    string    Cluster ID
  security_group.security_group.[N].cluster_name
    string    Cluster name
  security_group.security_group.[N].security_group_name
    string    Security group name
  security_group.security_group.[N].group_description
    string    Risk description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_time": 1716455965000,
  "kerberos": {
    "kerberos_info": [
      {
        "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
        "cluster_name": "mrs_noauth_autotest_do_not_del",
        "status": false
      }
    ],
    "result": "MEDIUM_RISK"
  },
  "public_network_access": {
    "public_network_info": [
      {
        "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
        "cluster_name": "mrs_noauth_autotest_do_not_del",
        "ip": "100.93.6.203",
        "status": true
      }
    ],
    "result": "MEDIUM_RISK"
  },
  "scanning": false,
  "security_group": {
    "result": "MEDIUM_RISK",
    "security_group": [
      {
        "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
        "cluster_name": "mrs_noauth_autotest_do_not_del",
        "group_description": "default",
        "security_group_name": "default"
      }
    ]
  },
  "task_id": "bd10160985ff47dd8f1edf8115a3cec3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

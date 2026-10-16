# ShowAutoKillTransactionConfig

This API is used to obtain the automatic transaction termination configuration of an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/transactions/get-auto-kill-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn 
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --type
    required    string    query    **Definition**:
    Type of transactions configured for automatic termination.
    **Constraints**:
    N/A
    **Range**:
    - exec_time：long transaction.
    - xlog_quantity：large transaction.
    
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowAutoKillTransactionConfig --cli-profile=profileName --project_id=value --instance_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  type
    string    **Definition**:
    Type of transactions configured for automatic termination.
    **Range**:
    N/A
  usernames.[N]
    array<string>    **Definition**:
    Usernames used as filter criteria.
  threshold
    integer    **Definition**:
    Threshold.
    **Range**:
    N/A
  auto_stop
    boolean    **Definition**:
    Whether to enable the function.
    **Range**:
    N/A
  database_names.[N]
    array<string>    **Definition**:
    All databases contained in the current instance.
  database_names_select.[N]
    array<string>    **Definition**:
    Database names used as filter criteria.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_stop": false,
  "database_names": [
    "postgres"
  ],
  "database_names_select": [
    "postgres"
  ],
  "threshold": 86400,
  "type": "exec_time",
  "usernames": [
    "root"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

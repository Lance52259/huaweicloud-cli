# ModifyTrainingQuotas

This API is used to modify the training resource quota of a user in ModelArts.
This API applies to the following scenario: When an administrator needs to adjust the training resource quota (such as job quota, auto-aging switch, and quota alarm notification), this API can be used. Before using this API, ensure that you have logged in and have the permission to modify the quota. After the modification is successful, the user's training resource quota is updated. If you do not have the required permission or the quota information is invalid, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/training-quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --quotas.[N].quota
    required    integer    body    **Definition**: Number of quotas.
    **Constraints**: The value constraints vary by resource type: job-retention-enabled can be 0 (disabled) or 1 (enabled); job-num-quota-notify is fixed to 0, and the SMN notification topic URN is stored in extra_info; for other resource types, the value must be no less than 1.
    **Range**: 0 to 2147483647.
    **Default Value**: N/A
  --quotas.[N].resource
    required    string    body    **Definition**: Resource type of the quota.
    **Constraints**: N/A
    **Range**: The enumerated values are as follows:
    - job-num: Job quantity quota
    - visual-job-num: Visualization job quantity quota
    - job-retention-enabled: User-level job auto-aging switch
    - job-num-quota-notify: Quota alarm SMN notification configuration
    **Default Value**: N/A
  --user_id
    required    string    body    **Definition**: User ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --quotas.[N].extra_info
    optional    string    body    **Definition**: Extra information of the quota.
    **Constraints**: When the resource is job-num-quota-notify, this field stores the SMN notification topic URN.
    **Range**: N/A
    **Default Value**: N/A
  --quotas.[N].used
    optional    integer    body    **Definition**: Number of used quotas.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. Run `hcloud ModelArts ModifyTrainingQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ModifyTrainingQuotas --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "quotas": [
      {
        "extra_info": "value",
        "quota": 1,
        "resource": "value",
        "used": 1
      }
    ],
    "user_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts ModifyTrainingQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user_id
    string    **Definition**: User ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  quotas.[N].resource
    string    **Definition**: Resource type of the quota.
    **Constraints**: N/A
    **Range**: The enumerated values are as follows:
    - job-num: Job quantity quota
    - visual-job-num: Visualization job quantity quota
    - job-retention-enabled: User-level job auto-aging switch
    - job-num-quota-notify: Quota alarm SMN notification configuration
    **Default Value**: N/A
  quotas.[N].quota
    integer    **Definition**: Number of quotas.
    **Constraints**: The value constraints vary by resource type: job-retention-enabled can be 0 (disabled) or 1 (enabled); job-num-quota-notify is fixed to 0, and the SMN notification topic URN is stored in extra_info; for other resource types, the value must be no less than 1.
    **Range**: 0 to 2147483647.
    **Default Value**: N/A
  quotas.[N].used
    integer    **Definition**: Number of used quotas.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  quotas.[N].extra_info
    string    **Definition**: Extra information of the quota.
    **Constraints**: When the resource is job-num-quota-notify, this field stores the SMN notification topic URN.
    **Range**: N/A
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "quota": 20000,
      "resource": "job-num"
    }
  ],
  "user_id": "fa412c98-6d94-42a2-891a-99cd1da93916"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

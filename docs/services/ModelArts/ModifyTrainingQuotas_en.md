# ModifyTrainingQuotas

This API is used to modify the training resource quota of a user in ModelArts.
This API applies to the following scenario: When an administrator needs to adjust the training resource quota (such as job quota, auto-aging switch, and quota alarm notification), this API can be used. Before using this API, ensure that you have logged in and have the permission to modify the quota. After the modification is successful, the user's training resource quota is updated. If you do not have the required permission or the quota information is invalid, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/training-quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ModifyTrainingQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ModifyTrainingQuotas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "quotas": [
      {
        "extra_info": "string",
        "quota": 0,
        "resource": "string",
        "used": 0
      }
    ],
    "user_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ModifyTrainingQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

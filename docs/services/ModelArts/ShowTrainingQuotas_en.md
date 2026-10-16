# ShowTrainingQuotas

This API is used to obtain the training resource quota of a user in ModelArts.
This API is used when you need to know the available training resource quota. Before using this API, ensure that you have logged in and have the permission to view the quota. The response body contains the number of created training jobs and the number of remaining training jobs that can be created. If you do not have the required permission or the quota information is empty, the API will return an error message or an empty list.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource
    optional    string    query    **Definition**: Resource type of the quota.
    **Constraints**: The supported parameter is **job-num**, which indicates job quotas.
    **Range**: N/A
    **Default Value**: N/A
  --user_id
    optional    string    query    **Definition**: User ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowTrainingQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].resource
    string    **Definition**: Resource type of quotas. The value can be **job-num**, which indicates job quotas.
    **Range**: N/A
  quotas.[N].quota
    integer    **Definition**: Number of quotas.
    **Range**: N/A
  quotas.[N].used
    integer    **Definition**: Number of used quotas.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "quota": 10000,
      "resource": "job-num",
      "used": 25
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

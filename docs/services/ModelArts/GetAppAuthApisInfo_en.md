# GetAppAuthApisInfo

This API is used to query the API authentication information of an application.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}/app-auth-apis`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    Service ID
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts GetAppAuthApisInfo --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apis.[N].api_id
    string    API ID
  apis.[N].api_method
    string    Request method, which can be **GET**, **POST**, **PUT**, **DELETE**, **HEAD**, **PATCH**, **OPTIONS**, or **ANY**. **ANY** is the default value.
  apis.[N].api_name
    string    API name
  apis.[N].api_remark
    string    API description. The value contains a maximum of 255 characters.
  apis.[N].auth_type
    string    API authentication mode. The options are: Enums:
    - **NONE**: no authentication
    - **APP**: App authentication
    - **IAM**: IAM authentication
  apis.[N].predict_url
    string    Prediction URL
  apis.[N].service_id
    string    Service ID
  apis.[N].service_name
    string    Service name
  apis.[N].support_app_code
    boolean    Whether to support the App code
  count
    integer    Number of records.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "api_id": "528087f0cfec48f7959db7834ee441cb",
      "api_method": "ANY",
      "api_name": "testNoneAuth",
      "api_remark": "string",
      "auth_type": "APP",
      "predict_url": "https://3565150c2e5c45d0989be40350dd80ed.apig.xxxxxx.com/test",
      "service_id": "bb149aac-5ff4-497c-bb73-acb751e20a11",
      "service_name": "service-hutest",
      "support_app_code": false
    }
  ],
  "count": 1,
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

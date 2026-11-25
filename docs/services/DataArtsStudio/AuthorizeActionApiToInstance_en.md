# AuthorizeActionApiToInstance

The API is used for operations such as authorization, authorization cancellation, application or renewal.
- Proactive API authorization: An API reviewer can initiate an API authorization request. After the API authorization is successful, the app can access the API within the validity period. API authorization includes authorization and renewal.
* Authorization: Apps are granted the right to access APIs within the validity period.
* Renewal: The validity period of the authorization is updated during renewal. The validity period can be extended but cannot be reduced.
- API authorization cancellation: An API reviewer can cancel the authorization relationship between an API and an app. After the API authorization is canceled, the app can no longer call the API. Before performing this operation, reserve at least two days for the app to make preparations.
- App authorization cancellation: The app owner can initiate a request to cancel the authorization relationship between an API and an app. After the API authorization is canceled, the app can no longer call the API. This operation requires no preparation time.
- App authorization application: An app owner can initiate an application for an API. After the application is approved by the API reviewer, the app can access the API. The authorization grants the app the right to access the API within the validity period. The API review is required.
- App renewal: The app owner can initiate a renewal request. The renewal will update the authorization validity period. The validity period can be extended but cannot be reduced. The renewal needs to be reviewed by the API.
> * It is recommended that you apply for your own API authorization or renewal without approval.
> * It is recommended that the app be used to cancel the authorization. No preparation time needs to be reserved.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/apis/authorize/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_id
    optional    string    body    API ID
  --app_id
    optional    string    body    App ID
  --apply_type
    optional    string    body    Application type
  --instance_id
    optional    string    body    Cluster ID
  --time
    optional    string    body    Expiration time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio AuthorizeActionApiToInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio AuthorizeActionApiToInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_id": "47046fe7830c1be77cb0dc23bd86afa5",
    "app_id": "908489209a320df61607355c57c82882",
    "apply_type": "APPLY_TYPE_AUTHORIZE",
    "instance_id": "APIG",
    "time": "2021-01-01T10:00:00.000Z"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio AuthorizeActionApiToInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListDataServiceMarketApis

This API is used to query the service catalog API list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/market`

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
  --asc_or_desc
    optional    string    body    Ascending and Descending.
  --auth_type
    optional    string    body    Specifies the authentication type.
  --is_authorized
    optional    boolean    body    Indicates whether to display authorized users.
  --is_hot_recently
    optional    boolean    body    Indicates whether to display the hot-selling status.
  --is_owner
    optional    boolean    body    Indicates whether to display the owner.
  --is_release_recently
    optional    boolean    body    Indicates whether to display the latest release.
  --is_update_recently
    optional    boolean    body    Indicates whether to display the latest updates.
  --limit
    optional    integer    body    Indicates the number of queried records.
  --market_sort_type
    optional    string    body    Sorting parameter.
  --offset
    optional    integer    body    Start coordinate of the query.
  --success_and_failure_rate
    optional    boolean    body    Indicates whether to display the success rate and failure rate in the last seven days.
  --visibility
    optional    string    body    API visibility. The options are as follows: WORKSPACE: visible to the workspace PROJECT: visible to the project DOMAIN: visible to the tenant SPECIFIC_PROJECT: visible to the specified project.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListDataServiceMarketApis --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDataServiceMarketApis --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asc_or_desc": "asc",
    "auth_type": "APP",
    "is_authorized": false,
    "is_hot_recently": false,
    "is_owner": false,
    "is_release_recently": false,
    "is_update_recently": false,
    "limit": 12,
    "market_sort_type": "updateTime",
    "offset": 0,
    "success_and_failure_rate": false,
    "visibility": "WORKSPACE"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListDataServiceMarketApis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of APIs.
  apis.[N].id
    string    API ID.
  apis.[N].name
    string    API name
  apis.[N].auth_type
    string    Specifies the authentication type.
  apis.[N].application_num
    integer    Number of authorized applications.
  apis.[N].call_num
    integer    Number of invoked requests.
  apis.[N].user_name
    string    Creator.
  apis.[N].create_time
    integer    Time when the bandwidth was specified.
  apis.[N].update_time
    integer    Update time.
  apis.[N].is_owner
    boolean    Indicates whether the API is in the current space.
  apis.[N].is_authorized
    boolean    Indicates whether the user is authorized.
  apis.[N].is_update_recently
    boolean    Indicates whether the API has been updated in the last three days.
  apis.[N].is_release_recently
    boolean    Indicates whether a new product is launched (APIs released within three days).
  apis.[N].is_hot_recently
    boolean    Indicates whether the product is a hot-selling product. (Users in other space have applied for the API within three days.)
  apis.[N].success_rate
    string    Success rate of API calls within seven days.
  apis.[N].failure_rate
    string    Invoking failure rate within seven days.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "application_num": 0,
      "auth_type": "NONE",
      "call_num": 1,
      "create_time": 1704420144000,
      "failure_rate": null,
      "id": "bb110fcffb5f319eb08939e877566d6a",
      "is_authorized": null,
      "is_hot_recently": null,
      "is_owner": null,
      "is_release_recently": null,
      "is_update_recently": null,
      "name": "bug_dws",
      "success_rate": null,
      "update_time": 1704532548000,
      "user_name": "ei_dayu_y00321344_01"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

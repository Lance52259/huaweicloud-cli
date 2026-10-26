# ShowApiAuthInfos

This API is used to obtain the authorization relationships between specified APIs and Apps. The API authentication mode must be App authentication. Administrators can obtain authorization information about all APIs. Common users can obtain only authorization information about APIs of services on which they have access permissions.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}/app-auth-apis/{{api_id}}/api-auths`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_id
    required    string    path    API ID
  --service_id
    required    string    path    Service ID.
  --app_ids
    optional    array<string>    query    App IDs to be displayed in plaintext.
  --app_name
    optional    string    query    App name. Fuzzy search is supported.
  --iphertext_enabled
    optional    boolean    query    Whether to display the AppSecret in plaintext.
  --limit
    optional    string    query    Number of items displayed on one page. The default value is **1000**.
  --offset
    optional    string    query    Sequence number of the page from which data is displayed on multiple pages. The default value is **0**.
  --order
    optional    string    query    Sorting mode of the returned App list. The value can be **asc** and **desc**. The default value is **asc**.
  --show_only
    optional    string    query    App information. Enums:
    - **AUTH**: Only information about authorized Apps is displayed.
    - **UNAUTH**: Only information about unauthorized Apps is displayed.
    By default, this parameter is left blank, indicating that information about all visible Apps is displayed.
  --sort_by
    optional    string    query    Sorting field of the returned App list. Enums:
    - **app_name**: application name
    - **created_at**: application creation time
    - **updated_at**: application update time
    The default value is **app_name**.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowApiAuthInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowApiAuthInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "api_id": "value",
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "app_ids": [
      "value1"
    ],
    "app_name": "value",
    "iphertext_enabled": true,
    "limit": "value",
    "offset": "value",
    "order": "value",
    "show_only": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowApiAuthInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  auths.[N].app.app_codes.[N]
    array<string>    App code list. When **app_type** is **APIC**, this parameter is left blank.
  auths.[N].app.app_id
    string    App ID
  auths.[N].app.app_key
    string    App key
  auths.[N].app.app_name
    string    App name
  auths.[N].app.app_remark
    string    App description, which is left blank by default. The value contains a maximum of 200 characters.
  auths.[N].app.app_secret
    string    App secret key
  auths.[N].app.app_type
    string    App type. Enums:
    - **APIC**: This App is registered with the ROMA Connect gateway.
    - **APIG**: This App is registered with the shared API gateway.
    - **DEDICATE_APIG**: This App is registered with the dedicated API gateway.
  auths.[N].app.bounded_api_count
    integer    Number of APIs bound to the app
  auths.[N].app.created_at
    integer    Time when an app is created
  auths.[N].app.project_id
    string    Project ID
  auths.[N].app.updated_at
    integer    App update time
  auths.[N].app.user_id
    string    ID of the user who creates the app
  auths.[N].authed
    boolean    Whether the API has been authorized to the app
  count
    integer    Number of queried authorizations
  total_count
    integer    Total number of authorizations
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auths": [
    {
      "app": {
        "app_codes": [
          "53a7c6de82be4671b93414adf98c1c507d5cef29fbdd48d88a4dddb668b0f0ad"
        ],
        "app_id": "fb1a9eadd87b48abbd74b8ba1755dffd",
        "app_key": "b11ae87581b04b5284aa92b0d4ae332c",
        "app_name": "app_13e0",
        "app_remark": "ds",
        "app_secret": "cb5d1b57368b4f129b635332a03bf0e3",
        "app_type": "APIG",
        "bounded_api_count": 28,
        "created_at": 1683173880900,
        "project_id": "04f258c84780d5a52f3bc00dc15aa5e7",
        "updated_at": 1700531228874,
        "user_id": "04f258c8fb00d42a1f65c00df88cc4dc"
      },
      "authed": true
    }
  ],
  "count": 1,
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

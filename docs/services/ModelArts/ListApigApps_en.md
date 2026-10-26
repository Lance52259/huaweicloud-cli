# ListApigApps

This API is used to obtain the basic information about APIG apps. You can obtain only the information about the apps created by yourself.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-auth/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_ids
    optional    array<string>    query    App IDs to be displayed in plaintext.
  --app_name
    optional    string    query    App name.
  --iphertext_enabled
    optional    boolean    query    Whether to display the AppSecret in plaintext.
  --limit
    optional    string    query    Number of items displayed on one page. The default value is **1000**.
  --offset
    optional    string    query    Sequence number of the page from which data is displayed on multiple pages. The default value is **0**.
  --order
    optional    string    query    Sorting mode of the returned app list. The value can be **asc** and **desc**. The default value is **asc**.
  --sort_by
    optional    string    query    Attribute by which the returned app list is sorted. The options are **app_name**, **created_at**, and **updated_at**. The default value is **app_name**.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListApigApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListApigApps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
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
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListApigApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apps.[N].app_codes.[N]
    array<string>    App code list. When **app_type** is **APIC**, this parameter is left blank.
  apps.[N].app_id
    string    App ID
  apps.[N].app_key
    string    App key
  apps.[N].app_name
    string    App name
  apps.[N].app_remark
    string    App description, which is left blank by default. The value contains a maximum of 200 characters.
  apps.[N].app_secret
    string    App secret key
  apps.[N].app_type
    string    App type. Enums:
    - **APIC**: This App is registered with the ROMA Connect gateway.
    - **APIG**: This App is registered with the shared API gateway.
    - **DEDICATE_APIG**: This App is registered with the dedicated API gateway.
  apps.[N].bounded_api_count
    integer    Number of APIs bound to the app
  apps.[N].created_at
    integer    Time when an app is created
  apps.[N].project_id
    string    Project ID
  apps.[N].updated_at
    integer    App update time
  apps.[N].user_id
    string    ID of the user who creates the app
  count
    integer    Number of queried apps
  total_count
    integer    Total number of apps
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apps": [
    {
      "app_codes": [
        "53a7c6de82be4671b93414adf98c1c507d5cef29fbdd48d88a4dddb668b0f0ad",
        "3b5930537438461b9a3e81e5f21d56b49eadbe1047174574b9d2dde859beec54",
        "55804013463d4344ac37775ff8f6e9d8343933f8f0be420cb2e87bb5aad4c6a3"
      ],
      "app_id": "fb1a9eadd87b48abbd74b8ba1755dffd",
      "app_key": "b11ae87581b04b5284aa92b0d4ae332c",
      "app_name": "app_13e0",
      "app_remark": "ds",
      "app_secret": "cb5d1b57368b4f129b635332a03bf0e3",
      "app_type": "APIG",
      "bounded_api_count": 29,
      "created_at": 1683173880900,
      "project_id": "04f258c84780d5a52f3bc00dc15aa5e7",
      "updated_at": 1703160524345,
      "user_id": "04f258c8fb00d42a1f65c00df88cc4dc"
    }
  ],
  "count": 1,
  "total_count": 1
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

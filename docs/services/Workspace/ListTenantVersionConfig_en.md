# ListTenantVersionConfig

Lists versions. You can query versions by version type, version number, operating system type, release time, version status, and version description. Fuzzy search of version description will search for the version description configured by SRE and the version description customized by the tenant.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/version-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_type
    required    integer    query    (Mandatory) Version type. The value can be **0** (server) or **1** (client).
  --limit
    optional    integer    query    Number of records on each page. The default value is **10**, and the maximum value is **20000**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --os_type
    optional    integer    query    OS type. The value can be **0** (Windows), **1** (Android), **2** (macOS), **3** (Linux UOS), **4** (Linux Ubuntu), **5** (Linux Kylin), or **6** (Linux).
  --publish_time_begin
    optional    string    query    Start time of the release time segment (format: yyyy-MM-dd HH:mm:ss).
  --publish_time_end
    optional    string    query    End time of the release time segment (format: yyyy-MM-dd HH:mm:ss).
  --release_note
    optional    string    query    Version description. (Fuzzy search is supported. The version description configured by SRE and the version description customized by the tenant are searched at the same time.)
  --version
    optional    string    query    Version number. (Fuzzy search is supported.)
  --version_status
    optional    string    query    Version status. The value can be **PREVIEW**, **RELEASED**, **OFFLINE**, or **OBSOLETE**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListTenantVersionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListTenantVersionConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "os_type": 1,
    "publish_time_begin": "value",
    "publish_time_end": "value",
    "release_note": "value",
    "version": "value",
    "version_status": "value",
    "version_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListTenantVersionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of records.
  records.[N].id
    string    Version ID.
  records.[N].version
    string    Version number.
  records.[N].version_type
    integer    Version type. The value can be **0** (server) or **1** (client).
  records.[N].os_type
    integer    OS type. The value can be **0** (Windows), **1** (Android), **2** (macOS), **3** (Linux UOS), **4** (Linux Ubuntu), **5** (Linux Kylin), **6** (Linux), **7** (Linux Ubuntu soft), or **8** (Linux Kylin V10).
  records.[N].release_note
    string    Update description.
  records.[N].custom_release_note
    string    Custom update description of the tenant.
  records.[N].version_download_url
    string    Version download address.
  records.[N].description
    string    Description.
  records.[N].version_status
    string    Version status. The value can be **PREVIEW**, **RELEASED**, **OFFLINE**, or **OBSOLETE**.
  records.[N].publish_time
    string    Release time.
  records.[N].stop_time
    string    Service end time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "custom_release_note": "{\n  \"en-US\": {\n    \"added\": [\"Added a login method.\"],\n    \"optimized\": [\"Optimized the page loading speed.\"]\n  }\n}",
      "description": "Test version.",
      "id": "123456",
      "os_type": 0,
      "publish_time": "2024-01-01T00:00:00",
      "release_note": "{\n  \"en-US\": {\n    \"added\": [\"Added a login method.\"],\n    \"optimized\": [\"Optimized the page loading speed.\"]\n  }\n}",
      "stop_time": "2028-01-01T00:00:00",
      "version": "24.6.3",
      "version_download_url": "https://download-package.com",
      "version_status": "RELEASED",
      "version_type": 0
    }
  ],
  "total_count": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowMetaClasses

Query CI classes in pages.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/classes`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --pageNo
    optional    integer    query    Indicates the number of a page. For example, **1** indicates the first page.
  --pageSize
    optional    integer    query    Indicates the number of CI classes on each page, which works together with **pageNo**.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowMetaClasses --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currentPage": 1,
  "objList": [
    {
      "description": "BASE CLASS",
      "id": 1,
      "name": "BaseClass"
    },
    {
      "description": "FLOATING_IPS",
      "id": 1000,
      "name": "CLOUD_FLOATING_IPS",
      "parentName": "BaseClass"
    }
  ],
  "pageSize": 2,
  "totalNum": 56,
  "totalPageNo": 28
}
```

## Common Error Codes

No built-in error code data for this service.

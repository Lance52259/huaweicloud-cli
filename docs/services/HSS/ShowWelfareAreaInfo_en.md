# ShowWelfareAreaInfo

This API is used to query the information in the news and promotions area of a monthly operations report.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/operational-report/welfare`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --x-language
    optional    string    header    language
```

## Examples

```bash
hcloud HSS ShowWelfareAreaInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hot_info.title
    string    **Definition**
    Key event title
    **Range**
    Length: 1 to 256
  hot_info.url_json
    string    **Definition**
    Key event links, including links in the Chinese mainland website, international website, and European website. The console redirects users to different links in different scenarios.
    **Range**
    Length: 0 to 65535
  version_update_info.title
    string    **Definition**
    Version update title
    **Range**
    Length: 1 to 256
  version_update_info.url_json
    string    **Definition**
    Version update links, including links in the Chinese mainland website, international website, and European website. The console redirects users to different links in different scenarios.
    **Range**
    Length: 0 to 65535
  activities_info.title
    string    **Definition**
    Promotion title
    **Range**
    Length: 1 to 256
  activities_info.url_json
    string    **Definition**
    Promotion links, including links in the Chinese mainland website, international website, and European website. The console redirects users to different links in different scenarios.
    **Range**
    Length: 0 to 65535
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "activities_info": {
    "title": "New Year Special is coming! Get HSS at a lower price.",
    "url_json": "{\"intl\": \"https://activity.xxxcloud.com/intl/zh-cn/beginner-discount.html\",\"hw_china\": \"https://activity.huaweicloud.com/Hisec.html\"}"
  },
  "hot_info": {
    "title": "Runc Container Escape Vulnerability (CVE-2024-21626) Security Notice",
    "url_json": "{\"hw_china\": \"https://bbs.xxxcloud.com/blogs/421434\"}"
  },
  "version_update_info": {
    "title": "HSS has been upgraded. Check out the new features!",
    "url_json": "{\"hw_china\": \"https://support.xxxcloud.com/technologyposter-hss2.0/hss_05_0011.html\"}"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

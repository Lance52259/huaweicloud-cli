# ShowPageNotices

This API is used to obtain notifications on a page.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/page-notices`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --page_location
    optional    string    query    **Definition**
    Page access location
    **Range**
    - **hostMgmt**: Servers & Quota - Servers
    - **hostProtectQuota**: Servers & Quota - Quotas
    - **containerNodeList**: Containers & Quota - Container Nodes
    - **containerProtectQuota**: Containers & Quota - Protection Quotas
    - **containerMirror**: Containers & Quota - Container Images
    - **container**: Containers & Quota - Containers
    - **clusterAgent**: Containers & Quota - Cluster Agents
    - **vulView**: Vulnerabilities - Vulnerability View
    - **vulHostView**: Vulnerabilities - Server View
    - **ransomwareProtection**: Ransomware Prevention
    - **policyMgmt**: Policies
    - **antiVirus**: Virus Scan
    - **hostAlarm**: Alarms - Server Alarms
    - **containerAlarm**: Alarms - Container Alarms
```

## Examples

```bash
hcloud HSS ShowPageNotices --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].page_location
    string    Page position
  data_list.[N].type
    string    Notification type. The options are as follows:
    - **links**: hyperlink
    - **text**: text
  data_list.[N].content
    string    Notification content.
  data_list.[N].title
    string    Notification title.
  data_list.[N].url
    string    Hyperlink
  data_list.[N].level
    string    **Definition**
    Level
    **Range**
    - **error**: critical
    - **warn**: major
    - **prompt**: prompt
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "content": "test",
      "level": "error",
      "page_location": "hssOverview",
      "title": "Notification.",
      "type": "links",
      "url": "string"
    }
  ],
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

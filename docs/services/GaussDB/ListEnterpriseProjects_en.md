# ListEnterpriseProjects

This API is used to query enterprise projects.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-projects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --limit
    optional    integer    query    Number of records returned by a query. The default value is **100**. The value must be a positive integer ranging from **1** to **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

```bash
hcloud GaussDB ListEnterpriseProjects --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enterprise_projects.[N].id
    string    Enterprise project ID.
  enterprise_projects.[N].name
    string    Enterprise project name.
  enterprise_projects.[N].description
    string    Description.
  enterprise_projects.[N].status
    string    Status.
    - **1**: normal
    - **0**: abnormal
  enterprise_projects.[N].created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  enterprise_projects.[N].updated
    string    Update time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enterprise_projects": [
    {
      "created": null,
      "description": null,
      "id": 0,
      "name": "default",
      "status": 1,
      "updated": null
    },
    {
      "created": "2023-06-12T02:14:28+0000",
      "description": null,
      "id": "5c7d11e0-3201-4558-bcce-1172137cf7e2",
      "name": "sjw-eps",
      "status": 1,
      "updated": "2023-06-12T02:14:28+0000"
    },
    {
      "created": "2023-05-06T08:33:03+0000",
      "description": null,
      "id": "12093327-28dc-46c5-8ba6-d42c9236f9d6",
      "name": "adf",
      "status": 1,
      "updated": "2023-05-06T08:33:03+0000"
    },
    {
      "created": "2023-03-16T01:38:13+0000",
      "description": null,
      "id": "07d90b3f-422b-40c9-b9b3-6d00d1d7a60b",
      "name": "eps-test",
      "status": 1,
      "updated": "2023-03-16T01:38:13+0000"
    }
  ],
  "total_count": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

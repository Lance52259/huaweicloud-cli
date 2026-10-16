# ListDashBoards

This API is used to query the dashboard list.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/aom/dashboards`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To query the instances in an enterprise project, enter the enterprise project ID.
    - To query the instances in all enterprise projects, enter **all_granted_eps**.
  --dashboard_type
    optional    string    query    Dashboard type.
```

## Examples

```bash
hcloud AOM ListDashBoards/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_size
    integer    Current page size.
  dashboards.[N].project_id
    string    Project ID, which can be obtained from the console or by calling an API. For details, see [Obtaining a Project ID](aom_04_0024.xml).
  dashboards.[N].dashboard_type
    string    Dashboard type.
  dashboards.[N].dashboard_title
    string    Dashboard name.
  dashboards.[N].dashboard_title_en
    string    Dashboard name.
  dashboards.[N].dashboard_id
    string    Dashboard ID.
  dashboards.[N].version
    string    Dashboard version.
  dashboards.[N].enterprise_project_id
    string    ID of the enterprise project to which the dashboard belongs. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
  dashboards.[N].folder_name
    string    Dashboard group name.
  dashboards.[N].folder_id
    string    Dashboard group ID.
  dashboards.[N].sync_data
    string    Number of dashboards to be synchronized.
  dashboards.[N].is_create_action
    boolean    Whether to add a dashboard.
    - false: Update a dashboard.
    - true: Add a dashboard.
  dashboards.[N].dashboard_tags.[N].{*}
    string    Dashboard tag.
  dashboards.[N].is_favorite
    boolean    Whether to add the dashboard to favorites.
    - true: Add a dashboard to favorites.
    - false: Do not add a dashboard to favorites.
  dashboards.[N].created
    integer    Time when the dashboard was created.
  dashboards.[N].updated
    integer    Time when the dashboard was updated.
  dashboards.[N].created_by
    string    Name of the account for adding the dashboard.
  dashboards.[N].updated_by
    string    Name of the account for updating the dashboard.
  dashboards.[N].charts
    object    Dashboard graph details.
  dashboards.[N].templating
    object    List of dashboard variables.
  dashboards.[N].display
    boolean    Display or not.
  dashboards.[N].query_count
    integer    Total number of queries.
  dashboards.[N].time_range
    string    Default time range for query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dashboards": [
    {
      "created": 1725009374,
      "created_by": "auto_admin",
      "dashboard_id": "387d****-5ff2-****-bcee-****cab9****",
      "dashboard_tags": [
        {
          "application_name": "sYRN095Z_AutoAPPtest"
        }
      ],
      "dashboard_title": "1EuBp3Hf0Df",
      "dashboard_type": "dashboard",
      "display": true,
      "enterprise_project_id": "0",
      "is_create_action": false,
      "is_favorite": false,
      "project_id": "2a47****cca5****8373****1bff****",
      "query_count": 1,
      "updated": 1733398075812,
      "version": "v1"
    }
  ],
  "page_size": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

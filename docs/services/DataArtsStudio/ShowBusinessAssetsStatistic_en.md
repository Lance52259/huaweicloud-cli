# ShowBusinessAssetsStatistic

This API is used to obtain logical asset statistics.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/asset/statistic/assets/business-assets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --limit
    optional    integer    query    pagination parameter, number per page.default all
  --offset
    optional    integer    query    pagination parameter, page number.default all
```

## Examples

```bash
hcloud DataArtsStudio ShowBusinessAssetsStatistic --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of subject area groups
  subject_area_group_statistics.[N].subject_area_group_name
    string    Name of the subject area group
  subject_area_group_statistics.[N].subject_area_group_name_en
    string    English name of the subject area group
  subject_area_group_statistics.[N].subject_area_group_guid
    string    GUID of the subject area group
  subject_area_group_statistics.[N].ordinal
    integer    Subject area group No.
  subject_area_group_statistics.[N].subject_area_count
    integer    Number of subject areas
  subject_area_group_statistics.[N].business_object_count
    integer    Number of business objects
  subject_area_group_statistics.[N].logic_entity_count
    integer    Number of logical entities
  subject_area_group_statistics.[N].subject_area_statistics.[N].subject_area_name
    string    Topic name
  subject_area_group_statistics.[N].subject_area_statistics.[N].subject_area_guid
    string    Subject area GUID
  subject_area_group_statistics.[N].subject_area_statistics.[N].ordinal
    integer    Subject area No.
  subject_area_group_statistics.[N].subject_area_statistics.[N].business_object_count
    integer    Number of business objects
  subject_area_group_statistics.[N].subject_area_statistics.[N].logic_entity_count
    integer    Number of logical entities
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "subject_area_group_statistics": [
    {
      "business_object_count": 1,
      "logic_entity_count": 1,
      "ordinal": 1,
      "subject_area_count": 1,
      "subject_area_group_guid": "ea60986c-7de3-4743-9ae3-2b3d8b030366",
      "subject_area_group_name": "subject_area_group",
      "subject_area_group_name_en": "subject_area_group",
      "subject_area_statistics": [
        {
          "business_object_count": 1,
          "logic_entity_count": 1,
          "ordinal": 1,
          "subject_area_guid": "e80d6b75-83a9-40aa-b621-59188690d28a",
          "subject_area_name": "subject_area"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

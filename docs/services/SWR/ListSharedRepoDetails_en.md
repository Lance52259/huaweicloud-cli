# ListSharedRepoDetails

Query the list of shared images.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v3/manage/shared-repositories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --shared_by
    required    string    query    self: indicates the images shared by you. thirdparty: images shared by others
  --limit
    optional    integer    query    Number of returned records. Note: The offset and limit parameters must be used together.
  --marker
    optional    integer    query    Specifies the start index for pagination query.
  --name
    optional    string    query    Image Repository Name
  --namespace
    optional    string    query    Name of an organization. Starts with a lowercase letter, followed by a lowercase letter, number, decimal point, underscore, or hyphen (A maximum of two consecutive underscores (_) are allowed. Decimal points, underscores (_), and hyphens (-) cannot be directly connected.) End with a lowercase letter or digit. The value contains 1 to 64 characters.
  --status
    optional    boolean    query    Check whether the images shared by others have expired. false: The sharing has expired. true: The sharing is normal.
```

## Examples

1. Run `hcloud SWR ListSharedRepoDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListSharedRepoDetails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "marker": 1,
    "name": "value",
    "namespace": "value",
    "shared_by": "value",
    "status": true
  }
}
```

```bash
hcloud SWR ListSharedRepoDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  repos.[N].id
    integer    Repository ID
  repos.[N].name
    string    Repository name
  repos.[N].category
    string    Repository category
  repos.[N].description
    string    Repository description
  repos.[N].size
    integer    Repository size
  repos.[N].is_public
    boolean    Whether the repository is public. When the value is **true**, it indicates the repository is public. When the value is **false**, it indicates the repository is private.
  repos.[N].num_images
    integer    Number of images in the repository, ranging from 0 to 9,223,372,036,854,775,807
  repos.[N].num_download
    integer    Download times
  repos.[N].created_at
    string    Time when a repository is created. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  repos.[N].updated_at
    string    Time when a repository is updated. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  repos.[N].domain_name
    string    Account name
  repos.[N].namespace_name
    string    Namspace name
  repos.[N].status
    boolean    Query images shared by others: specifies whether the shared images have expired. Query images shared by yourself: The default value is **false**, which is meaningless.
  nextMarker
    integer    Start position for querying data on the next page during pagination query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nextMarker": 1,
  "repos": [
    {
      "category": "linux",
      "created_at": "2017-01-01T00:00:00Z",
      "domain_name": "test",
      "id": 1,
      "is_public": false,
      "name": "nginx",
      "namespace_name": "root",
      "num_download": 0,
      "num_images": 2,
      "size": 200977474,
      "status": true,
      "updated_at": "2017-09-11T03:00:02.542841141Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

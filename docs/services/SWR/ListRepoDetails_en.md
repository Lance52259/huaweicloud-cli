# ListRepoDetails

Querying Details About the Image Repository List.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v3/manage/repos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --category
    optional    string    query    Image repository type. The value can be **app_server**, **linux**, **framework_app**, **database**, **lang**, **other**, **windows**, or **arm**.
  --is_public
    optional    boolean    query    Whether to be public or private. The value true indicates public, and the value false indicates private.
  --limit
    optional    integer    query    Number of returned records,default value 100,max value 1000.
  --marker
    optional    integer    query    Specifies the start index for pagination query.
  --name
    optional    string    query    Image repository name
  --namespace
    optional    string    query    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListRepoDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListRepoDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "category": "value",
    "is_public": true,
    "limit": 1,
    "marker": 1,
    "name": "value",
    "namespace": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListRepoDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
      "updated_at": "2017-09-11T03:00:02.542841141Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

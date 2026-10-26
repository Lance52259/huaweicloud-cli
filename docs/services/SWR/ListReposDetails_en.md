# ListReposDetails

Query image repository list.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/repos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --category
    optional    string    query    Image repository type. The value can be **app_server**, **linux**, **framework_app**, **database**, **lang**, **other**, **windows**, or **arm**.
  --filter
    optional    string    query    Ensure that at least one parameter in the following table is transferred. **{center}** can be **self** (your own image) or **thirdparty** (third-party image). By default, the value is set to **self**. **{namespace}** indicates the organization name, which supports fuzzy match.
    **{name}** indicates the image repository name, which supports fuzzy match. **{category}** indicates the image repository type. The value can be **app_server**, **linux**, **framework_app**, **database**, **lang**, **other**, **windows**, or **arm**.
    **{limit}** indicates the number of returned records, and **{offset}** indicates the start index. Parameters **offset** and **limit** should always be used together. **{order_column}** indicates sorting by column. The value can be **name**, **updated_time**, or **tag_count**. **{order_type}** indicates the sorting type.
    The value can be **desc** (descending order) or **asc** (ascending order). Parameters **order_column** and **order_type** should always be used together.
  --limit
    optional    string    query    Number of returned records,default 100,max 1000. Note: The offset and limit parameters must be used together.
  --name
    optional    string    query    Image repository name
  --namespace
    optional    string    query    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --offset
    optional    string    query    Specifies the start index. Note: The offset and limit parameters must be used together.
  --order_column
    optional    string    query    Sorted by column. The value can be updated_at (sorted by update time). Note: The order_column and order_type parameters must be used together.
  --order_type
    optional    string    query    Sorting type. The value can be desc (descending order) or asc (ascending order). Note: The order_column and order_type parameters must be used together.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListReposDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListReposDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "category": "value",
    "filter": "value",
    "limit": "value",
    "name": "value",
    "namespace": "value",
    "offset": "value",
    "order_column": "value",
    "order_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListReposDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    Repository name
  [N].category
    string    Repository category (to be changed; one image will have multiple labels)
  [N].description
    string    Repository description
  [N].size
    integer    Repository size
  [N].is_public
    boolean    Whether the repository is public. When the value is **true**, it indicates the repository is public. When the value is **false**, it indicates the repository is private.
  [N].num_images
    integer    Number of images in the repository, ranging from 0 to 9,223,372,036,854,775,807
  [N].num_download
    integer    Download times
  [N].created_at
    string    Time when a repository is created. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  [N].updated_at
    string    Time when a repository is updated. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  [N].logo
    string    Repository logo address (not in use)
  [N].url
    string    URL of the repository logo (not in use)
  [N].path
    string    External image pull address, for example, **swr.cn-north-1.myhuaweicloud.com/namespace/repository**.
  [N].internal_path
    string    Internal image pull address, for example, **10.125.0.198:20202/namespace/repository**.
  [N].domain_name
    string    Tenant name
  [N].namespace
    string    Tenant namespace
  [N].tags.[N]
    array<string>    Image tag list
  [N].status
    boolean    Query images shared by others: specifies whether the shared images have expired. Query images shared by yourself: The default value is **false**, which is meaningless.
  [N].total_range
    integer    The total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "category": "linux",
    "created_at": "2017-01-01T00:00:00Z",
    "domain_name": "root",
    "internal_path": "10.125.0.198:20202/namespace/repository",
    "is_public": false,
    "name": "nginx",
    "namespace": "root",
    "num_download": 0,
    "num_images": 2,
    "path": "swr.cn-north-1.myhuaweicloud.com/namespace/repository",
    "size": 200977474,
    "status": "\u0001false\n\"total_ranage\"  4\n",
    "tags": [
      "latest",
      "log"
    ],
    "updated_at": "2017-09-11T03:00:02.542841141Z",
    "url": ""
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

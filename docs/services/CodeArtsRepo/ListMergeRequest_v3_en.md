# ListMergeRequest

Obtaining the List of Warehouse Combination Requests

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/repositories/{{repository_id}}/merge_request`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    Warehouse Short ID
  --page
    optional    string    query    Indicates the page number.
  --per_page
    optional    string    query    Number of data records on each page
  --search
    optional    string    query    Match Condition
  --state
    optional    string    query    Match Conditions
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequest/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequest/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "page": "value",
    "per_page": "value",
    "search": "value",
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequest/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.closed
    number    Closed Merge Requests
  result.merge_requests.[N].author.id
    number    User ID.
  result.merge_requests.[N].author.name
    string    User Name
  result.merge_requests.[N].author.state
    string    Status
  result.merge_requests.[N].author.username
    string    User iamId
  result.merge_requests.[N].author.name_cn
    string    Chinese name
  result.merge_requests.[N].author.avatar_url
    string    Profile picture URL.
  result.merge_requests.[N].author.email
    string    email box
  result.merge_requests.[N].closed_at
    string    Closing time
  result.merge_requests.[N].created_at
    string    Created
  result.merge_requests.[N].description
    string    Combination Request Description
  result.merge_requests.[N].devcloud_source_branch
    string    Source Branch
  result.merge_requests.[N].id
    number    Combination request ID.
  result.merge_requests.[N].iid
    number    Sequence number of a combination request in the current warehouse.
  result.merge_requests.[N].merge_request_assignee_list.[N].id
    number    User ID.
  result.merge_requests.[N].merge_request_assignee_list.[N].name
    string    User Name
  result.merge_requests.[N].merge_request_assignee_list.[N].state
    string    Status
  result.merge_requests.[N].merge_request_assignee_list.[N].username
    string    User iamId
  result.merge_requests.[N].merge_request_assignee_list.[N].name_cn
    string    Chinese name
  result.merge_requests.[N].merge_request_assignee_list.[N].avatar_url
    string    Profile picture URL.
  result.merge_requests.[N].merge_request_assignee_list.[N].email
    string    email box
  result.merge_requests.[N].merge_status
    string    Can Be Merged?
  result.merge_requests.[N].source_branch
    string    Source Branch
  result.merge_requests.[N].state
    string    Combination Request Status
  result.merge_requests.[N].target_branch
    string    Target Branch
  result.merge_requests.[N].title
    string    Title
  result.merge_requests.[N].updated_at
    string    Update time.
  result.merged
    number    Number of Merged Requests
  result.opened
    number    Number of merging requests when the function is enabled
  result.total
    number    Total number of combination requests
  status
    string    Response Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "closed": 0,
    "merge_requests": [
      {
        "author": {
          "id": 1234,
          "name": "codehub_example",
          "state": "active",
          "username": "e0c068bf68c44bfab87b763ff85da277"
        },
        "closed_at": "2021-12-08T16:34:50.000+08:00",
        "created_at": "2021-12-08T16:34:49.000+08:00",
        "description": "merge \"branch123\" into \"master\"\nCreate the dsadsad11 file.",
        "devcloud_source_branch": "branch123",
        "id": 6670,
        "iid": 1,
        "merge_request_assignee_list": [
          {
            "id": 3333,
            "name": "Example Account",
            "state": "active",
            "username": "a618e34bd5704be3ae3395dfede06041"
          },
          {
            "id": 6747,
            "name": "Example Account",
            "state": "active",
            "username": "42dd0277cfb048dea856e4ee352e937d"
          }
        ],
        "merge_status": "can_be_merged",
        "source_branch": "branch123",
        "state": "opened",
        "target_branch": "master",
        "title": "tesafrds.",
        "updated_at": "2021-12-08T16:39:24.000+08:00"
      }
    ],
    "merged": 0,
    "opened": 1,
    "total": 1
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# AddTagV2

Adding a Tag

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v2/repositories/{{repository_id}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    Warehouse Primary Key ID
  --ref
    required    string    body    Branch Name
  --tag_name
    required    string    body    Tag Name
  --message
    optional    string    body    Remarks
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo AddTagV2/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddTagV2/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "message": "string",
    "ref": "string",
    "tag_name": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo AddTagV2/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.name
    string    Tag Name
  result.message
    string    Remarks
  result.commit.id
    string    Submit the corresponding SHA ID.
  result.commit.short_id
    string    Submit the corresponding short SHA ID.
  result.commit.created_at
    string    Created
  result.commit.title
    string    Submit Title
  result.commit.parent_ids.[N]
    array<string>    Parent Submission ID
  result.commit.message
    string    Details
  result.commit.author_name
    string    Author
  result.commit.committer_name
    string    Requester
  result.commit.committed_date
    string    Submitted
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "commit": {
      "author_name": "devcloud_codehub_l00314597_01",
      "committed_date": "2022-03-08T03:14:39.000Z",
      "committer_name": "devcloud_codehub_l00314597_01",
      "created_at": "2022-03-08T03:14:39.000Z",
      "id": "3b68902cf0eb7de3d5c8757e4a990bc3fe0af349",
      "message": "Creating a File",
      "parent_ids": [
        "08618c900a4048aae7e4cd88913d3d521eae02eb"
      ],
      "short_id": "3b68902c",
      "title": "Creating a File"
    },
    "message": "test message",
    "name": "test_tag_name"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

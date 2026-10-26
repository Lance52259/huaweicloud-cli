# AddProtectBranchV2

Creating a Protection Branch

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `PUT /v2/repositories/{{repository_id}}/branch/{{branch_name}}/protect`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --branch_name
    required    string    path    Branch name.
  --repository_id
    required    integer    path    Warehouse Primary Key ID
  --access_level.merge_access_level
    required    integer    body    Merge permission. 0: No one can merge. 30: Developers and administrators can merge. 40: Administrators can merge. The merge permission must be greater than or equal to the submit permission.
  --access_level.push_access_level
    required    integer    body    Submission permission. The options are as follows: 0: no one can submit; 30: developers and administrators can submit; 40: administrators can submit.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo AddProtectBranchV2/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddProtectBranchV2/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_level": {
      "merge_access_level": 1,
      "push_access_level": 1
    }
  },
  "path": {
    "branch_name": "value",
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo AddProtectBranchV2/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Branch name.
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
  result.protected
    boolean    Whether to protect DWDM.
  result.developers_can_push
    boolean    Allow Developer to Submit
  result.developers_can_merge
    boolean    Allow Developers to Merge
  result.master_can_push
    boolean    Allow Administrator to Submit
  result.master_can_merge
    boolean    Indicates whether to allow administrators to merge.
  result.no_one_can_push
    boolean    No one is allowed to submit.
  result.no_one_can_merge
    boolean    No one is allowed to merge.
  result.in_an_opened_merge_request
    boolean    Indicates whether a combination request is opened.
  status
    string    Response Status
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
    "developers_can_merge": false,
    "developers_can_push": false,
    "in_an_opened_merge_request": false,
    "master_can_merge": false,
    "master_can_push": false,
    "name": "master",
    "no_one_can_merge": true,
    "no_one_can_push": true,
    "protected": true
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

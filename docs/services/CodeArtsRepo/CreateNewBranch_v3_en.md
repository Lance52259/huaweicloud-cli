# CreateNewBranch

This API is used to create a branch in a specified repository based on the repository ID.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v2/repositories/{{repository_id}}/branches`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    string    path    Primary key ID of a warehouse.
  --branch_name
    required    string    body    Branch Name
  --ref
    required    string    body    Source Branch Name
```

## Examples

```bash
hcloud CodeArtsRepo CreateNewBranch/v3 --cli-profile=profileName --repository_id=value --branch_name=value --ref=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

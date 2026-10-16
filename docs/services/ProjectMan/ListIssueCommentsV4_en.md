# ListIssueCommentsV4

Obtains comments on a work item.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues/{{issue_id}}/comments`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    integer    path    Identifies a work item.
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 100 records can be displayed.
  --offset
    optional    integer    query    Pagination index, offset
```

## Examples

```bash
hcloud ProjectMan ListIssueCommentsV4 --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of comments
  comments.[N].comment
    string    Indicates the comment content.
  comments.[N].id
    integer    Identifies a comment.
  comments.[N].created_time
    string    Indicates the time when the comment is made.
  comments.[N].timestamp
    string    Iteration comment time, which is a long integer timestamp.
  comments.[N].user.user_num_id
    integer    Identifies a user who has posted a comment.
  comments.[N].user.user_name
    string    Indicates the name of the user who has posted a comment.
  comments.[N].user.nick_name
    string    Indicates the nickname of the user who has posted a comment.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "comments": [
    {
      "comment": "\u003cp\u003eCall fee\u003c/p\u003e",
      "created_time": "2019-10-18",
      "id": 2777430,
      "timestamp": "1684220287000",
      "user": {
        "nick_name": "My name needs to be very, very long to detect the problem.",
        "user_name": "devcloud_devcloud_test_01",
        "user_num_id": 4091
      }
    }
  ],
  "total": 3
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

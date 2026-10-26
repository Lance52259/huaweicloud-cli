# ListUsers

Query user list

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/csms/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    Max Record number in one page
  --offset
    required    integer    query    Query number of page
  --org_id
    optional    string    query    organization id
  --user_info
    optional    string    query    User name, support fuzzy query, Max length: 64
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS ListUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS ListUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "org_id": "value",
    "user_info": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS ListUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    User total count
  users.[N].user_id
    string    User id
  users.[N].org_id
    string    Organization of user
  users.[N].user_name
    string    User name
  users.[N].name
    string    name
  users.[N].mobile
    string    mobile phone number
  users.[N].email
    string    Email address
  users.[N].pwd_must_modify
    boolean    Whether to force change password when login in at first time
  users.[N].pwd_change_at
    string    Time when password changed
  users.[N].created_at
    string    Creation time
  users.[N].updated_at
    string    Update time
  users.[N].disabled
    string    Whether is disabled
  users.[N].grade
    string    grade
  users.[N].locked
    string    Whether is locked
  users.[N].extension
    string    customized extension properties
  users.[N].user_org_relation_list.[N].org_id
    string    Organization id
  users.[N].user_org_relation_list.[N].relation_type
    string    Relation type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "users": [
    {
      "created_at": "2022-03-31 16:46:02.964",
      "disabled": false,
      "extension": {},
      "grade": 1,
      "locked": false,
      "mobile": "12345678901",
      "name": "zhangsan",
      "org_id": "20220331135144180-0FA5-EE3B69068",
      "pwd_change_at": "2022-03-31 16:47:51.481",
      "pwd_must_modify": false,
      "updated_at": "2022-03-31 16:48:44.073",
      "user_id": "20220331164602949-904C-D475B60AE",
      "user_name": "zhangsan",
      "user_org_relation_list": [
        {
          "org_id": "20220331135144180-0FA5-EE3B69068",
          "relation_type": 1
        },
        {
          "org_id": "20220415103506608-AF59-5CC9081B9",
          "relation_type": 0
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListApplications

This API is used to list applications. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/applications`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter ListApplications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter ListApplications --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  applications.[N].application_urn
    string    Application URN.
  applications.[N].application_provider_urn
    string    Application provider URN.
  applications.[N].assignment_config
    string    Whether an application needs to be assigned.
  applications.[N].assignment_config.assignment_required
    boolean    Whether an application needs to be assigned.
  applications.[N].created_date
    integer    Time when an application is created.
  applications.[N].description
    string    Application description.
  applications.[N].instance_urn
    string    URN of an IAM Identity Center instance.
  applications.[N].name
    string    Application display name.
  applications.[N].portal_options
    string    Portal option settings.
  applications.[N].portal_options.visible
    boolean    Whether an application is visible on the user portal.
  applications.[N].portal_options.visibility
    string    Application visibility on the portal.
  applications.[N].portal_options.sign_in_options
    string    Portal login options.
  applications.[N].portal_options.sign_in_options.origin
    string    Method of redirecting to an application from IAM Identity Center.
  applications.[N].portal_options.sign_in_options.application_url
    string    URL for receiving application authentication requests.
  applications.[N].status
    string    Application status.
  applications.[N].application_account
    string    Huawei Cloud account.
  page_info
    string    Pagination information.
  page_info.next_marker
    string    If present, more output is available than that included in the current response. To get the next part of the output, use this value in the request parameter in a subsequent call to the same API. You should repeat calling until the **next_marker** parameter is null in a response.
  page_info.current_count
    integer    Number of items returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "applications": [
    {
      "application_account": "8c1eef3a241945f69c3d3a6b0252e783",
      "application_provider_urn": "IdentityCenter:::applicationProvider:custom-saml",
      "application_urn": "IdentityCenter::8c1eef3a241945f69c3d3a6b0xxxxx:application:ins-36218e5b4c2c0504/apl-e7f30081e5ff428c",
      "assignment_config": {
        "assignment_required": true
      },
      "created_date": 1752041671967,
      "description": "ApplicationStartUrl",
      "instance_urn": "IdentityCenter::8c1eef3a241945f69c3d3a6bxxxxx:instance:ins-36218e5b4c2c0504",
      "name": "ApplicationStartUrl",
      "portal_options": {
        "sign_in_options": {
          "application_url": "",
          "origin": "IDENTITY_CENTER"
        },
        "visibility": "ENABLED",
        "visible": true
      },
      "status": "ENABLED"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

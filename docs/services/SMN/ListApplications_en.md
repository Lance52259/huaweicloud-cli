# ListApplications

This API is used to query platform applications.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/applications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the maximum number of records in each query.
    
    The number ranges from 1 to 100 and is generally 10, 20, or 50. Specifies the number of resources returned on each page. The default number is 100.
  --name
    optional    string    query    Specifies the application name entered for a search.
    
    Backward fuzzy match is supported. The name contains a maximum of 64 characters, including only letters, underscores (_), and digits.
  --offset
    optional    integer    query    Specifies the offset.
    
    If the offset is an integer greater than 0 but less than the number of resources, all resources in excess of this offset will be queried. The default offset is 0.
  --platform
    optional    string    query    Specifies the application platform.
    
    Only HMS, APNS, and APNS_SANDBOX are supported.
    
    HMS is a platform for developers to push Android messages.
    
    APNS and APNS_SANDBOX are platforms for pushing iOS messages.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN ListApplications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN ListApplications --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "platform": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  application_count
    integer    Specifies the number of returned applications. No matter what offset and limit values you have set in the request, this parameter always returns the total number of applications in your account.
  applications.[N].name
    string    Specifies the application name.
  applications.[N].platform
    string    Specifies the application platform.
  applications.[N].create_time
    string    Specifies when an application was created. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  applications.[N].application_urn
    string    Specifies the unique resource ID of an application.
  applications.[N].application_id
    string    Specifies the application ID, which is unique.
  applications.[N].enabled
    string    Specifies whether the platform application is enabled.
  applications.[N].apple_certificate_expiration_date
    string    Specifies the time when the Apple certificate expires. This parameter is available only for the APNS and APNS_SANDBOX platforms. The value is a UTC time in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_count": 2,
  "applications": [
    {
      "apple_certificate_expiration_date": "2018-03-09T12:21:40Z",
      "application_id": "b1b8643dc12b4g77ad6e35a16003119b",
      "application_urn": "urn:smn:regionId:429ffced18074da0938112f2c362b935:app-APNS-application_name001",
      "create_time": "2018-02-08T08:30:16Z",
      "enabled": "true",
      "name": "application_name001",
      "platform": "APNS"
    },
    {
      "apple_certificate_expiration_date": "2018-03-09T12:21:40Z",
      "application_id": "a3a4643dc12b4g77ad6e35a16002558c",
      "application_urn": "urn:smn:regionId:429ffced18074da0938112f2c362b935:app-APNS-application_name002",
      "create_time": "2018-01-11T12:58:58Z",
      "enabled": "true",
      "name": "application_name002",
      "platform": "APNS"
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

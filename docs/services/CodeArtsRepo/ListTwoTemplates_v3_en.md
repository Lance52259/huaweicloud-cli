# ListTwoTemplates

Obtaining the List of Public Sample Templates

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/repositories/repository-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --page_no
    required    integer    query    Indicates the page number.
  --page_size
    required    integer    query    Number of data records on each page
  --date_order
    optional    string    query    Sorting Templates by Date
  --enter_type
    optional    string    query    Template category
  --language
    optional    string    query    Language
  --pipeline
    optional    string    query    Whether pipelines are supported
  --platform
    optional    string    query    Template Platform Type
  --region
    optional    string    query    Region Name
  --search
    optional    string    query    Template Name
  --type
    optional    string    query    Template Public Type
  --used_time_order
    optional    string    query    Sorting Profile Reference Times
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListTwoTemplates/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListTwoTemplates/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "date_order": "value",
    "enter_type": "value",
    "language": "value",
    "page_no": 1,
    "page_size": 1,
    "pipeline": "value",
    "platform": "value",
    "region": "value",
    "search": "value",
    "type": "value",
    "used_time_order": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListTwoTemplates/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.projects.[N].id
    integer    Unique ID of a template.
  result.projects.[N].name
    string    Template Name
  result.projects.[N].template_name
    string    Name of the warehouse associated with the template.
  result.projects.[N].tags.[N]
    array<string>    Template Label
  result.projects.[N].description
    string    Description
  result.projects.[N].brief_introduction
    string    Introduction to Model Templates
  result.projects.[N].auto_pending_pipelines
    integer    Whether to automatically create a pipeline
  result.projects.[N].language
    string    Template Language Classification
  result.projects.[N].created_at
    string    Time when the template was created.
  result.projects.[N].used_times
    integer    Number of times a profile is referenced
  result.projects.[N].liked_times
    integer    Number of times that a template is liked.
  result.projects.[N].creator_name
    string    Template Creator
  result.projects.[N].https_url
    string    Template HTTPS Link
  result.total
    integer    Templates
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "projects": [
      {
        "auto_pending_pipelines": 0,
        "brief_introduction": "javaMavenDemo",
        "created_at": "Sep 25, 2019 4:03:31 PM",
        "creator_name": "Codehub",
        "description": "javaMavenDemo",
        "https_url": "https://codehub.alpha.devcloud.inhuawei.com/chentest00001/javaMavenDemo.git",
        "id": 453613,
        "language": "OTHERS",
        "liked_times": 1,
        "name": "javaMavenDemo",
        "tags": [
          "UnsupportedPipeline",
          "OTHERS",
          "Kunpeng ARM64"
        ],
        "template_name": "javaMavenDemo",
        "used_times": 58
      }
    ],
    "total": 100
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

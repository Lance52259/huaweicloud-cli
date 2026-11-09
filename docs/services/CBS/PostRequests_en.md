# PostRequests

For QABot, questions entered by users serve as the input, and top N (N is 5 by default) knowledge points matching the input serve as the output. The knowledge points are sorted by score in descending order.

- Service: CBS (CBS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/qabots/{{qabot_id}}/requests`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --qabot_id
    required    string    path    Q&A bot ID, which is in the UUID format. For example, 303a0a00-c88a-43e3-aa2f-d5b8b9832b02. This parameter is displayed in the Q&A Bot Name/ID column of the QABot console.
  --question
    required    string    body    User question.
  --session_id
    required    string    body    Session ID, which is a custom character string used to differentiate sessions.
  --chat_enable
    optional    boolean    body    The default value is true
    true indicates that the chit-chat is used when the bot does not know how to reply.
    false indicates that the chit-chat is not used when the bot does not know how to reply.
  --extends.domains.[N]
    optional    array<string>    body    Domain list. Multiple domains are separated by semicolons (;). If certain domains are specified, the API matches answers from the domains. If no domains are specified, the API matches answers from the entire knowledge base of the user.
    
    Currently, a maximum of 10 domains are supported.
  --extends.top
    optional    integer    body    Number of answers. The default value is 5. The value ranges from 1 to 10.
  --operate_type
    optional    integer    body    Transferred when the API is called to label the Q&A behavior. The default value is 0. It is displayed in the Q&A log.
    
    •Value 0 indicates that a user inputs a question.
    •Value 1 indicates that a user clicks a question from the hot questions.
    •Value 3 indicates that a user clicks a question in the Recommend Questions area.
    •Value 4 indicates that a user clicks a question in the prompted questions.
  --threshold_enable
    optional    boolean    body    Value true indicates that the internal threshold is enabled. If this parameter is set to true, the answer with threshold processing performed is returned.
    Value false indicates that the internal threshold is disabled. If this parameter is set to false, the original answer is returned.
  --user_id
    optional    string    body    User ID, which uniquely identifies a user.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBS PostRequests --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBS PostRequests --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "chat_enable": true,
    "extends": {
      "domains": [
        {}
      ],
      "top": 0
    },
    "operate_type": 0,
    "question": "string",
    "session_id": "string",
    "threshold_enable": true,
    "user_id": "string"
  },
  "path": {
    "project_id": "value",
    "qabot_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBS PostRequests --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
    
    This parameter is not included when the API fails to be called.
  question
    string    Question.
    
    This parameter is not included when the API fails to be called.
  answers.[N].qa_pair_id
    string    Q&A pair ID.
  answers.[N].st_question
    string    Standard question.
  answers.[N].score
    number    Similarity score, which is accurate to three decimal places.
  answers.[N].domain
    string    Domain.
  answers.[N].answer
    string    Answer.
  answers.[N].ex_questions.[N].content
    string    Extended question.
  extends.domains.[N]
    array<string>    Domain list. Multiple domains are separated by semicolons (;). If certain domains are specified, the API matches answers from the domains. If no domains are specified, the API matches answers from the entire knowledge base of the user.
    
    Currently, a maximum of 10 domains are supported.
  extends.top
    integer    Number of answers. The default value is 5. The value ranges from 1 to 10.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "answers": [
    {
      "answer": "The user account is incorrect",
      "domain": "Desktop Cloud",
      "qa_pair_id": "123",
      "score": 0.952,
      "st_question": "Desktop cloud cannot be opened"
    }
  ],
  "question": "Desktop cloud cannot be opened",
  "request_id": "303a0a00-c88a"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CBS.0022",
  "error_msg": "session_id can not be null"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

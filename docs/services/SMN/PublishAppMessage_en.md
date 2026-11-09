# PublishAppMessage

Sending an Application Message

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/endpoints/{{endpoint_urn}}/publish`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint_urn
    required    string    path    Specifies the unique resource identifier of the endpoint. To obtain it, see [Querying the Endpoints of an Application](smn_api_58004.xml).
  --message
    optional    string    body    Select either message or message_structure.
    
    message: Publish an application message.
    
    message_structure: Publish an application message using a message structure.
    
    Specifies the message content. HMS, APNS, and APNS_SANDBOX are supported.
    
    HMS is a platform for developers to push Android messages.
    
    APNS and APNS_SANDBOX are platforms for pushing iOS messages.
    
    Message content for HMS cannot exceed 2 KB.
    
    Message content for APNS and APNS_SANDBOX cannot exceed 4 KB.
    
    For details about the message content format requirements of the push platform, see the format of the application message body.
    
    HMS transparent push message
    
    {
      "hps": {
        "msg": {
          "type": 1,
          "body": {
            "key": "value"
          }
        }
      }
    }
    
    Huawei notification push message
    
    {
      "hps": {
        "msg": {
          "type": 3,
          "body": {
            "content": "Push message content",
            "title": "Push message content"
          },
          "action": {
            "type": 1,
            "param": {
              "intent": "#Intent;compo=com.rvr/.Activity;S.W=U;end"
            }
          }
        },
        "ext": {
          "biTag": "Trump",
          "icon": "http://upload.w.org/00/150pxsvg.png"
        }
      }
    }
    
    Apple platform message
    {
      "aps": {
        "alert": "hello world"
      }
    }
  --message_structure
    optional    string    body    Specifies the message content. HMS, APNS, and APNS_SANDBOX are supported.
    
    HMS is a platform for developers to push Android messages.
    
    APNS and APNS_SANDBOX are platforms for pushing iOS messages.
    
    Message content for HMS cannot exceed 2 KB.
    
    Message content for APNS and APNS_SANDBOX cannot exceed 4 KB.
    
    For details about the message content format requirements of the push platform, see the format of the application message body.
    
    HMS transparent push message
    
    {
      "HMS": {
        "hps": {
          "msg": {
            "type": 1,
            "body": {
              "key": "value"
            }
          }
        }
      }
    }
    
    Huawei notification push message
    
    {
      "HMS": {
        "hps": {
          "msg": {
            "type": 3,
            "body": {
              "content": "Push message content",
              "title": "Push message content"
            },
            "action": {
              "type": 1,
              "param": {
                "intent": "#Intent;compo=com.rvr/.Activity;S.W=U;end"
              }
            }
          },
          "ext": {
            "biTag": "Trump",
            "icon": "http://upload.w.org/00/150pxsvg.png"
          }
        }
      }
    }
    
    Apple platform message
    
    {
      "APNS": {
        "aps": {
          "alert": "hello world"
        }
      }
    }
  --time_to_live
    optional    string    body    Specifies message TTL (counting from the time when you make the sending request).SMN will count the time a message already consumed in the SMN system before forwarding it to the mobile push platform. The message will be forwarded only when the time it consumed in SMN is less than the TTL, and the consumed time is deducted from the TTL. If the consumed time has exceeded the TTL, the message will be discarded.The time period is measured in seconds, and the default TTL is 3600s (one hour). The retention period must be a positive integer less than or equal to 86,400 (3600 x 24).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN PublishAppMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN PublishAppMessage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "message": {
      "hps": {
        "msg": {
          "action": {
            "param": {
              "intent": "#Intent;compo=com.HC.SmnAppPush.defaultAction/.Activity;S.W=U;end"
            },
            "type": 1
          },
          "body": {
            "content": "hello world",
            "title": "hello world"
          },
          "type": 3
        }
      }
    },
    "message_structure": {
      "HMS": {
        "hps": {
          "msg": {
            "action": {
              "param": {
                "intent": "#Intent;compo=com.HC.SmnAppPush.defaultAction/.Activity;S.W=U;end"
              },
              "type": 1
            },
            "body": {
              "content": "hello world",
              "title": "hello world"
            },
            "type": 3
          }
        }
      }
    },
    "time_to_live": "3600"
  },
  "path": {
    "endpoint_urn": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN PublishAppMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  message_id
    string    Specifies the message ID, which is unique.
  request_id
    string    Specifies the request ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message_id": "bf94b63a5dfb475994d3ac34664e24f2",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

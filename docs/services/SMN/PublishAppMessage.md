# PublishAppMessage

将消息直发给endpoint设备。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/endpoints/{{endpoint_urn}}/publish`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --endpoint_urn
    required    string    path    Endpoint的唯一资源标识，可通过[查询Application的Endpoint列表](smn_api_58004.xml)获取该标识
  --message
    optional    string    body    message与message_structure二者选其一。
    
    message, App消息发布。
    
    message_structure, 使用消息结构体方式的App消息发布。
    
    app推送的消息内容，当前支持的推送平台有HMS、APNS、APNS_SANDBOX。
    
    HMS是为开发者提供的消息推送平台。
    
    APNS和APNS_SANDBOX是用于推送iOS消息的服务平台。
    
    HMS平台指定的消息内容不超过2K。
    
    APNS和APNS_SANDBOX平台的消息内容不能超过4K。
    
    推送平台的消息内容格式要求详情见application消息体格式。
    
    华为透传消息
    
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
    
    华为系统通知栏消息
    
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
    
    苹果平台消息格式
    {
      "aps": {
        "alert": "hello world"
      }
    }
  --message_structure
    optional    string    body    app推送的消息内容，当前支持的推送平台有HMS、APNS、APNS_SANDBOX。
    
    HMS是为开发者提供的消息推送平台。
    
    APNS和APNS_SANDBOX是用于推送iOS消息的服务平台。
    
    HMS平台指定的消息内容不超过2K。
    
    APNS和APNS_SANDBOX平台的消息内容不能超过4K。
    
    推送平台的消息内容格式要求详情见application消息体格式。
    
    华为透传消息
    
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
    
    华为系统通知栏消息
    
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
    
    苹果平台消息格式
    
    {
      "APNS": {
        "aps": {
          "alert": "hello world"
        }
      }
    }
  --time_to_live
    optional    string    body    消息发送的生存时间，是相对于发布时间的。
    
    SMN系统将移动推送消息转交给推送平台前，会计算该消息在系统消耗的时间。只有消耗的时间小于time_to_live时，SMN才会将消息转交给推送平台，并将time_to_live减去消耗的时间传递给推送平台，否则消息废弃。
    
    time _to_live的单位是s，变量默认值是3600s，即一小时。值为正整数且小于等于3600*24。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMN PublishAppMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN PublishAppMessage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMN PublishAppMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message_id
    string    唯一的消息ID。
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message_id": "bf94b63a5dfb475994d3ac34664e24f2",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

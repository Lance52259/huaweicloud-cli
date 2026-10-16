# UpdateTopicAccessPolicy

更新Topic权限。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics/accesspolicy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --topics.[N].name
    required    string    body    topic名称。
  --topics.[N].policies.[N].access_policy
    required    string    body    权限类型。
      - all：发布+订阅
      - pub：发布
      - sub：订阅
  --topics.[N].policies.[N].app_id
    required    string    body    集成应用key。
  --topics.[N].policies.[N].app_name
    required    string    body    应用名称。
  --topics.[N].description
    optional    string    body    描述。
  --topics.[N].policies.[N].owner
    optional    boolean    body    是否为创建topic时所选择的应用。
    
    默认为false。
  --topics.[N].policies.[N].tag
    optional    string    body    权限类型对应的标签。
    
    当权限类型是all时，发布和订阅的标签用符号“&”隔开。
    
    当有多个标签时，标签用符号“||”隔开。
  --topics.[N].sensitive_word
    optional    string    body    敏感字段。
```

## 请求示例

1. 执行 `hcloud ROMA UpdateTopicAccessPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateTopicAccessPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "topics": [
      {
        "description": "value",
        "name": "value",
        "policies": [
          {
            "access_policy": "value",
            "app_id": "value",
            "app_name": "value",
            "owner": true,
            "tag": "value"
          }
        ],
        "sensitive_word": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA UpdateTopicAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

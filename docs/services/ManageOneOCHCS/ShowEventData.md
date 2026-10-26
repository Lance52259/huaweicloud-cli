# ShowEventData

从CES获取主机配置的接口。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/V1.0/{project_id}/event-data"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/event-data`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dim.0
    required    string    query    指标的维度，格式为：dim.0=instance_id,db2f7577-0be3-4369-b5fc-2a84ff47871b。
  --from
    required    integer    query    查询数据起始时间。UNIX时间戳，单位毫秒。
  --namespace
    required    string    query    命名空间,如 SYS.ECS。
  --to
    required    integer    query    查询数据截止时间UNIX时间戳，单位毫秒。from必须小于to。
  --type
    required    string    query    事件类型，只允许字母、下划线、中划线，字母开头，长度不超过64，如instance_host_info。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowEventData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowEventData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim.0": "value",
    "from": 1,
    "namespace": "value",
    "to": 1,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowEventData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datapoints": [
    {
      "timestamp": 1450231200000,
      "type": "instance_host_info",
      "value": "xxx"
    },
    {
      "timestamp": 1450231200000,
      "type": "instance_host_info",
      "value": "xxx"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。

# SendEventData

向CES发送主机配置信息的接口。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://ip:port/V1.0/{project_id}/event-data"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/event-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].collect_time
    required    integer    body    数据采集的时间，格式为timestamp (ms)。
  --[N].event.dimensions.[N].name
    required    string    body    告警描述，只能包含0-9/az/A-Z/_/-或汉字，长度0-256。
  --[N].event.dimensions.[N].value
    required    string    body    告警描述，只能包含0-9/az/A-Z/_/-或汉字，长度0-256。
  --[N].event.namespace
    required    string    body    指标命名空间，必须以字母开头，只能包含0-9/a-z/AZ/_，总长度最短为3，最大为32。
  --[N].event.type
    required    string    body    事件类型，只允许字母、下划线、中划线，以字母或汉字开头，长度不超过64，如instance_host_info。
  --[N].ttl
    required    integer    body    数据的有效期，超出该有效期则自动删除该数据，取值范围(0-604800](1周)，单位为秒。
  --[N].value
    required    string    body    主机配置信息，可以为任意字符串，最大长度为4k。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS SendEventData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS SendEventData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "collect_time": 1,
    "event": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "namespace": "value",
      "type": "value"
    },
    "ttl": 1,
    "value": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS SendEventData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。

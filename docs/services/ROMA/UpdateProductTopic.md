# UpdateProductTopic

更新产品主题

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/link/instances/{{instance_id}}/products/{{product_id}}/topics/{{topic_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --product_id
    required    integer    path    产品ID
  --topic_id
    required    integer    path    产品主题ID
  --name
    required    string    body    主题名称，Topic类格式必须以“/”进行分层，区分每个类目。其中第一个为用户自定义的版本号；第二个已经规定好，为${deviceId}通配设备ID；第三个为用户自定义的topic类名。Topic类组成即为：/${version}/${deviceId}/${customizePart}。简单来说，Topic类：/v1/${deviceId}/customizePart是具体Topic：/v1/deviceid1/customizePart1和/v1/deviceid2/customizePart2等的集合。
  --permission
    required    integer    body    主题权限 0-发布 1-订阅
  --version
    required    string    body    版本号,输入2-50个字符。值以字母或数字开头和结尾。仅允许使用字母，数字，中划线和点号。
  --description
    optional    string    body    描述，长度0-200
```

## 请求示例

1. 执行 `hcloud ROMA UpdateProductTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateProductTopic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "permission": 1,
    "version": "value"
  },
  "path": {
    "instance_id": "value",
    "product_id": 1,
    "project_id": "value",
    "topic_id": 1
  }
}
```

```bash
hcloud ROMA UpdateProductTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  product_id
    integer    归属产品ID
  topic_id
    integer    产品主题ID
  permission
    integer    主题权限 0-发布 1-订阅
  topic_name
    string    主题名称
  version
    string    版本号
  description
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "description",
  "permission": 1,
  "product_id": 122888,
  "topic_id": 17,
  "topic_name": "/3.0/${deviceId}/t1",
  "version": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

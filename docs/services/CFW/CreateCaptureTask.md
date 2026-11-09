# CreateCaptureTask

创建抓包任务，每个任务只能执行一次。

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/capture-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --destination.address
    required    string    body    地址
  --destination.address_type
    required    integer    body    目的地址类型0 ipv4，1 ipv6
  --destination.type
    required    integer    body    输入地址类型，目前只支持0，手工输入类型
  --duration
    required    integer    body    抓包时长，以分钟为单位
  --max_packets
    required    integer    body    最大抓包数，以个为单位
  --name
    required    string    body    抓包任务名称
  --service.protocol
    required    integer    body    协议类型:TCP为6，UDP为17，ICMP为1，ICMPV6为58，ANY为-1，手动类型不为空，自动类型为空
  --source.address
    required    string    body    地址
  --source.address_type
    required    integer    body    目的地址类型0 ipv4，1 ipv6
  --source.type
    required    integer    body    输入地址类型，目前只支持0，手工输入类型
  --service.dest_port
    optional    string    body    目的端口
  --service.source_port
    optional    string    body    源端口
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW CreateCaptureTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW CreateCaptureTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "destination": {
      "address": "string",
      "address_type": 0,
      "type": 0
    },
    "duration": 0,
    "max_packets": 0,
    "name": "string",
    "service": {
      "dest_port": "string",
      "protocol": 0,
      "source_port": "string"
    },
    "source": {
      "address": "string",
      "address_type": 0,
      "type": 0
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW CreateCaptureTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    防火墙ID
  data.name
    string    防火墙名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "ebf891cd-2163-48a0-9963-6309f99dd3c4",
    "name": "test"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

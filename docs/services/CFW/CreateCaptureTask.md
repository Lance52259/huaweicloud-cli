# CreateCaptureTask

创建抓包任务，每个任务只能执行一次。

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/capture-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CFW CreateCaptureTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW CreateCaptureTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "destination": {
      "address": "value",
      "address_type": 1,
      "type": 1
    },
    "duration": 1,
    "max_packets": 1,
    "name": "value",
    "service": {
      "dest_port": "value",
      "protocol": 1,
      "source_port": "value"
    },
    "source": {
      "address": "value",
      "address_type": 1,
      "type": 1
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

```bash
hcloud CFW CreateCaptureTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

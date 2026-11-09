# AddServiceItems

批量添加服务组成员

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service-items`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --service_items.[N].dest_port
    required    string    body    目的端口
  --service_items.[N].protocol
    required    integer    body    协议类型:TCP为6，UDP为17，ICMP为1，ICMPV6为58，ANY为-1，手动类型不为空，自动类型为空
  --service_items.[N].source_port
    required    string    body    源端口
  --set_id
    required    string    body    服务组id，可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
  --service_items.[N].description
    optional    string    body    服务成员描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW AddServiceItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW AddServiceItems --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "service_items": [
      {
        "description": "this is a service item",
        "dest_port": "22",
        "protocol": 0,
        "source_port": "80"
      }
    ],
    "set_id": "789b00b6-9013-4245-9c41-6227e60f8a3f"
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
hcloud CFW AddServiceItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.items.[N].id
    string    服务组成员id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "items": [
      {
        "id": "cc41c4af-86e8-4ed2-80ad-87d399aeaed0"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200001",
  "error_msg": "空参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

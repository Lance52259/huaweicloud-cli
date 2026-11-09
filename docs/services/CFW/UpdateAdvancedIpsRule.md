# UpdateAdvancedIpsRule

创建频率IPS规则

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/advanced-ips-rule`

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
  --ips_rule_id
    required    string    body    高级ips规则id
  --ips_rule_type
    required    integer    body    ips规则类型：0表示敏感目录扫描、1表示反弹xshell
  --object_id
    required    string    body    防护对象id
  --status
    required    integer    body    频率ips规则状态，0表示关闭，1表示打开
  --action
    optional    integer    body    动作：0表示仅记录日志、1表示拦截session、2表示拦截ip
  --param
    optional    string    body    包含特殊参数的JSON字符串
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW UpdateAdvancedIpsRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateAdvancedIpsRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": 0,
    "ips_rule_id": "string",
    "ips_rule_type": 0,
    "object_id": "string",
    "param": "string",
    "status": 0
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
hcloud CFW UpdateAdvancedIpsRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    数据id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "7d453586-524f-4a1d-a827-34d80389378f"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

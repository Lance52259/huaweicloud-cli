# AddDomainSet

添加域名组

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/domain-set`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，字段废弃
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    0
  --domain_names.[N].domain_name
    required    string    body    **参数解释**：
    域名
    **约束限制**：
    不涉及
    **取值范围**：
    域名格式，如www.example.com
    **默认取值**：
    不涉及
  --fw_instance_id
    required    string    body    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    域名组名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --object_id
    required    string    body    **参数解释**：
    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得
    **约束限制**：
    type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为1的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    域名组描述
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --domain_names.[N].description
    optional    string    body    **参数解释**：
    域名描述
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --domain_set_type
    optional    integer    body    **参数解释**：
    域名组类型
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：应用域名组
    - 1：网络域名组
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW AddDomainSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW AddDomainSet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "domain_names": [
      {
        "description": "string",
        "domain_name": "string"
      }
    ],
    "domain_set_type": 0,
    "fw_instance_id": "string",
    "name": "string",
    "object_id": "string"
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
hcloud CFW AddDomainSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    域名组id
    **取值范围**：
    不涉及
  data.name
    string    **参数解释**：
    域名组名称
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "e43db369-a863-45ed-8850-58d6b571b1ab",
    "name": "test"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

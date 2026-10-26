# ListDomains

获取域名组下域名列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/domain-set/domains/{{domain_set_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_set_id
    required    string    path    **参数解释**：
    域名组id，可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --limit
    required    integer    query    **参数解释**：
    每页显示个数
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    不涉及
    **取值范围**：
    大于或等于0
    **默认取值**：
    0
  --domain_name
    optional    string    query    **参数解释**：
    域名名称
    **约束限制**：
    域名格式，如www.example.com
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，配置后可根据企业项目过滤不同企业项目下的资产，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW ListDomains --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListDomains --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_set_id": "value",
    "project_id": "value"
  },
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW ListDomains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    **参数解释**：
    每页显示个数
    **取值范围**：
    1-1024
  data.offset
    integer    **参数解释**：
    偏移量：指定返回记录的开始位置
    **取值范围**：
    大于或等于0
  data.project_id
    string    **参数解释**：
    项目ID
    **取值范围**：
    不涉及
  data.records.[N].domain_address_id
    string    **参数解释**：
    域名地址id
    **取值范围**：
    不涉及
  data.records.[N].domain_name
    string    **参数解释**：
    域名
    **取值范围**：
    不涉及
  data.records.[N].description
    string    **参数解释**：
    域名描述
    **取值范围**：
    不涉及
  data.set_id
    string    **参数解释**：
    域名组id
    **取值范围**：
    不涉及
  data.total
    integer    **参数解释**：
    域名总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 200,
    "offset": 0,
    "project_id": "14181c1245cf4fd786824efe1e2b9388",
    "records": [
      {
        "description": "",
        "domain_address_id": "6718279e-9761-4623-a48d-b16957b19e1b",
        "domain_name": "www.example.com"
      }
    ],
    "set_id": "78719348-6d79-477e-acec-676a29842ab2",
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

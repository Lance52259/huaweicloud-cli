# UpdateResourceViews

更新CMDB跨账号资源视图。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/resource/views/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    视图ID，长度1~32之间。
  --name
    required    string    body    **参数解释：**
    视图名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    用户自定义编辑。
    **默认取值：**
    不涉及。
  --organization_unit_ids.[N]
    required    array<string>    body    **参数解释：**
    组织单元id。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，视图所聚合的组织单元id列表。
    **默认取值：**
    不涉及。
  --resource_types.[N]
    required    array<string>    body    **参数解释：**
    资源类型列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，用户创建视图时，选择的资源，资源对应类别组合成资源类型列表。
    **默认取值：**
    不涉及
  --view_type
    required    string    body    **参数解释：**
    视图类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --domain_ids.[N]
    optional    array<string>    body    **参数解释：**
    视图包含的租户账号id值组成列表。
    **取值范围：**
    不涉及。
    example:
      - id1
      - id2
  --organization_id
    optional    string    body    **参数解释：**
    组织ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    视图归属的组织id。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateResourceViews --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateResourceViews --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain_ids": [
      {}
    ],
    "name": "name-test",
    "organization_id": "organizationalId",
    "organization_unit_ids": [
      {}
    ],
    "resource_types": [
      {}
    ],
    "view_type": "organizational"
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateResourceViews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    视图id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "686b63cb101fbf1cdab37803"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListFullTreetaggroup

根据租户id查询租户下的标签树

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`GET /rdm_{{appName}}_app/services/rdm/basic/api/taggroup/queryFullTree`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    required    string    query    应用ID
```

## 请求示例

```bash
hcloud IDT ListFullTreetaggroup --cli-profile=profileName --appName=value --applicationId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    ID
  [N].name
    string    名称
  [N].parentId
    string    父节点ID
  [N].tagType
    string    标签类型，对应TagGroupType枚举名称
  [N].type
    integer    节点类型：0-标签，1-分组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "children": [
      null
    ],
    "id": "string",
    "name": "string",
    "parentId": "string",
    "tagType": "string",
    "type": 0
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。

# CreateDataclassType

新增数据类类型

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}/types`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dataclass_id
    required    string    path    数据类的唯一ID
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --enabled
    required    boolean    body    类型启用禁用状态，启用：true，禁用：false
  --sla
    required    integer    body    响应时长
  --business_code
    optional    string    body    自定义类型标识。创建类型时代表类型标识；创建子类型时代表子类型标识。（自定义类型必填，其余类型不填）
  --category
    optional    string    body    类型名称，告警类型、事件类型、威胁情报、漏洞类型必填；自定义类型不填
  --category_code
    optional    string    body    类型标识。告警类型、事件类型、威胁情报、漏洞类型必填；自定义类型不填
  --dataclass_business_code
    optional    string    body    数据类业务编码，创建自定义类型必填。（其余类型不填）
  --description
    optional    string    body    类型描述
  --level
    optional    integer    body    类型层级，创建自定义类型必填，枚举值：1-类型，2-子类型。（其余类型不填）
  --name
    optional    string    body    自定义类型名称。创建类型时，代表类型名称，创建子类型时，代表子类型名称。（自定义类型必填，其余类型不填）
  --sub_category
    optional    string    body    子类型名称，告警类型、事件类型必填；威胁情报、漏洞类型、自定义类型不填
  --sub_category_code
    optional    string    body    子类型标识。告警类型、事件类型必填；威胁情报、漏洞类型、自定义类型不填
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateDataclassType/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateDataclassType/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "business_code": "category_code",
    "category": "string",
    "category_code": "category_code",
    "dataclass_business_code": "string",
    "description": "my own type",
    "enabled": true,
    "level": 1,
    "name": "category",
    "sla": 6400,
    "sub_category": "string",
    "sub_category_code": "string"
  },
  "path": {
    "dataclass_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateDataclassType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    类型id
  dataclass_id
    string    数据类id
  domain_id
    string    账号id
  project_id
    string    项目id
  workspace_id
    string    工作空间id
  region_id
    string    局点id
  layout_id
    string    布局id
  layout_name
    string    布局名称
  category
    string    数据类类型分类
  category_code
    string    数据类类型分类编码
  sub_category
    string    数据类类型名称
  sub_category_code
    string    数据类类型业务编码
  description
    string    数据类类型描述
  enabled
    boolean    状态
  level
    integer    事件等级
  is_built_in
    boolean    是否内置，true内置，false非内置
  sla
    integer    响应时长
  creator_id
    string    创建人id
  creator_name
    string    创建人名称
  modifier_id
    string    修改人id
  modifier_name
    string    修改人名称
  create_time
    string    创建时间
  update_time
    string    修改时间
  dataclass_business_code
    string    所属数据类业务编码
  sub_count
    integer    类型分类下子类型数目
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "TestAlertCategory",
  "category_code": "Test Alert Category Code",
  "create_time": "2025-12-19T17:31:27Z+0800",
  "creator_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
  "creator_name": "l00644738",
  "dataclass_business_code": "Alert",
  "dataclass_id": "",
  "description": "",
  "domain_id": "",
  "enabled": true,
  "id": "2312dad0-0fc0-314d-bf18-5a87e99c3b16",
  "is_built_in": false,
  "layout_id": "",
  "layout_name": "",
  "modifier_id": "",
  "modifier_name": "",
  "project_id": "15645222e8744afa985c93dab6341da6",
  "region_id": "",
  "sla": 86400000,
  "sub_category": "TestAlertSubType",
  "sub_category_code": "Test Alert Sub Type Code",
  "workspace_id": "ea956472-44a9-47d6-808b-03b95d06f355"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

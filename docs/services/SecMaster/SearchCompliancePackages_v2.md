# SearchCompliancePackages

查询遵从包列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/compliance-packages/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释：**
    语言，参考值：zh-cn、en-us
    **约束限制：**
    不涉及
    **取值范围：**
    zh-cn：中文环境
    en-us：英文环境
    **默认取值：**
    不涉及
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    body    遵从包描述
  --limit
    optional    integer    body    分页大小
  --name
    optional    string    body    遵从包名称
  --offset
    optional    integer    body    偏移量
  --state
    optional    integer    body    表示该遵从包的状态
    0：停用
    1: 启用
  --type
    optional    integer    body    表示该遵从包的类型
    0：内置
    1: 自定义
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster SearchCompliancePackages/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster SearchCompliancePackages/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "操作系统配置基线的描述",
    "limit": 10,
    "name": "操作系统配置基线",
    "offset": 10,
    "state": "操作系统配置基线的描述",
    "type": "操作系统配置基线的描述"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster SearchCompliancePackages/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    遵从包总数
  builtin_compliance_num
    integer    内置遵从包数量
  customized_compliance_num
    integer    自定义遵从包数量
  disabled_compliance_num
    integer    停用遵从包数量
  enabled_compliance_num
    integer    启用遵从包数量
  compliance_packages.[N].uuid
    string    遵从包的uuid
  compliance_packages.[N].name
    string    遵从包的名称
  compliance_packages.[N].version
    string    遵从包的版本号
  compliance_packages.[N].owner
    string    遵从包的责任人
  compliance_packages.[N].spec_catalog_vo_list.[N].uuid
    string    目录ID唯一标识，UUID
  compliance_packages.[N].spec_catalog_vo_list.[N].serial_number
    integer    目录的位置顺序
  compliance_packages.[N].spec_catalog_vo_list.[N].level_number
    integer    目录的层级关系
  compliance_packages.[N].spec_catalog_vo_list.[N].root
    string    该目录所在遵从包UUID
  compliance_packages.[N].spec_catalog_vo_list.[N].parent
    string    该目录的父目录UUID，如果等于为第一层目录，则为遵从包UUID
  compliance_packages.[N].spec_catalog_vo_list.[N].is_leaf
    boolean    该目录是否是叶子节点
    0：不是
    1：是
  compliance_packages.[N].spec_catalog_vo_list.[N].check_items.[N].uuid
    string    检查项uuid
  compliance_packages.[N].spec_catalog_vo_list.[N].check_items.[N].name
    string    检查项的名称
  compliance_packages.[N].description
    string    对遵从包的描述
  compliance_packages.[N].classify
    string    遵从包的分类
  compliance_packages.[N].areas
    string    遵从包适用的领域
  compliance_packages.[N].region
    string    遵从包适用的区域
  compliance_packages.[N].state
    integer    表示遵从包的状态
    0：未启用
    1: 启用
  compliance_packages.[N].type
    integer    表示遵从包的类型
    0：内置
    1: 自定义
  compliance_packages.[N].check_items_num
    integer    表示该遵从包包含的检查项个数
  compliance_packages.[N].has_auto_check_items
    boolean    表示该遵从包是否包含自动检查项
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "builtin_compliance_num": 10,
  "compliance_packages": [
    {
      "areas": "test",
      "check_items_num": 0,
      "classify": "test",
      "description": "test spec",
      "has_auto_check_items": true,
      "name": "testForApie",
      "owner": "l123",
      "region": "test",
      "spec_catalog_vo_list": [
        {
          "check_items": [
            {
              "name": "test checkitem",
              "uuid": "3f9d8c0e-2a1b-4d3c-9a7b-1f2e3d4c5b6a"
            }
          ],
          "is_leaf": true,
          "level_number": 0,
          "parent": "909494e3-558e-46b6-a9eb-07a8e18ca621",
          "root": "909494e3-558e-46b6-a9eb-07a8e18ca621",
          "serial_number": 2,
          "uuid": "909494e3-558e-46b6-a9eb-07a8e18ca621"
        }
      ],
      "state": 0,
      "type": 0,
      "uuid": "102c8876-f111-4ee9-b499-80450711df6f",
      "version": "1.0"
    }
  ],
  "count": 10,
  "customized_compliance_num": 10,
  "disabled_compliance_num": 10,
  "enabled_compliance_num": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SecMaster.00040006",
  "error_msg": "Invalid request parameters"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SecMaster.90010015",
  "error_msg": "Unauthorized request"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SecMaster.00040011",
  "error_msg": "Internal system error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

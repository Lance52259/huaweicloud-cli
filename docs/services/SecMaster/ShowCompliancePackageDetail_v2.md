# ShowCompliancePackageDetail

查询遵从包详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/compliance-packages/{{compliance_packages_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --compliance_packages_id
    required    string    path    遵从包uuid
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowCompliancePackageDetail/v2 --cli-profile=profileName --project_id=value --X-Language=value --compliance_packages_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uuid
    string    遵从包的uuid
  name
    string    遵从包的名称
  version
    string    遵从包的版本号
  owner
    string    遵从包的责任人
  spec_catalog_vo_list.[N].uuid
    string    目录ID唯一标识，UUID
  spec_catalog_vo_list.[N].serial_number
    integer    目录的位置顺序
  spec_catalog_vo_list.[N].level_number
    integer    目录的层级关系
  spec_catalog_vo_list.[N].root
    string    该目录所在遵从包UUID
  spec_catalog_vo_list.[N].parent
    string    该目录的父目录UUID，如果等于为第一层目录，则为遵从包UUID
  spec_catalog_vo_list.[N].is_leaf
    boolean    该目录是否是叶子节点
    0：不是
    1：是
  spec_catalog_vo_list.[N].check_items.[N].uuid
    string    检查项uuid
  spec_catalog_vo_list.[N].check_items.[N].name
    string    检查项的名称
  description
    string    对遵从包的描述
  classify
    string    遵从包的分类
  areas
    string    遵从包适用的领域
  region
    string    遵从包适用的区域
  state
    integer    表示遵从包的状态
    0：未启用
    1: 启用
  type
    integer    表示遵从包的类型
    0：内置
    1: 自定义
  check_items_num
    integer    表示该遵从包包含的检查项个数
  has_auto_check_items
    boolean    表示该遵从包是否包含自动检查项
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
          "name": "test spec",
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

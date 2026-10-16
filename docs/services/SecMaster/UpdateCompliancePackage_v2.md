# UpdateCompliancePackage

更新遵从包

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/compliance-packages/{{compliance_packages_id}}`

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
  --name
    required    string    body    遵从包的名称
  --state
    required    integer    body    表示遵从包的状态
    0：未启用
    1: 启用
  --uuid
    required    string    body    遵从包的uuid
  --areas
    optional    string    body    遵从包适用的领域
  --check_items_num
    optional    integer    body    表示该遵从包包含的检查项个数
  --classify
    optional    string    body    遵从包的分类
  --description
    optional    string    body    对遵从包的描述
  --has_auto_check_items
    optional    boolean    body    表示该遵从包是否包含自动检查项
  --owner
    optional    string    body    遵从包的责任人
  --region
    optional    string    body    遵从包适用的区域
  --spec_catalog_vo_list.[N].check_items.[N].name
    optional    string    body    检查项的名称
  --spec_catalog_vo_list.[N].check_items.[N].uuid
    optional    string    body    检查项uuid
  --spec_catalog_vo_list.[N].is_leaf
    optional    boolean    body    该目录是否是叶子节点
    0：不是
    1：是
  --spec_catalog_vo_list.[N].level_number
    optional    integer    body    目录的层级关系
  --spec_catalog_vo_list.[N].parent
    optional    string    body    该目录的父目录UUID，如果等于为第一层目录，则为遵从包UUID
  --spec_catalog_vo_list.[N].root
    optional    string    body    该目录所在遵从包UUID
  --spec_catalog_vo_list.[N].serial_number
    optional    integer    body    目录的位置顺序
  --spec_catalog_vo_list.[N].uuid
    optional    string    body    目录ID唯一标识，UUID
  --type
    optional    integer    body    表示遵从包的类型
    0：内置
    1: 自定义
  --version
    optional    string    body    遵从包的版本号
```

## 请求示例

1. 执行 `hcloud SecMaster UpdateCompliancePackage/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateCompliancePackage/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "areas": "value",
    "check_items_num": 1,
    "classify": "value",
    "description": "value",
    "has_auto_check_items": true,
    "name": "value",
    "owner": "value",
    "region": "value",
    "spec_catalog_vo_list": [
      {
        "check_items": [
          {
            "name": "value",
            "uuid": "value"
          }
        ],
        "is_leaf": true,
        "level_number": 1,
        "parent": "value",
        "root": "value",
        "serial_number": 1,
        "uuid": "value"
      }
    ],
    "state": 1,
    "type": 1,
    "uuid": "value",
    "version": "value"
  },
  "path": {
    "compliance_packages_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateCompliancePackage/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SecMaster.00000000",
  "message": "Success."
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

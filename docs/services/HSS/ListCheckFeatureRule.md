# ListCheckFeatureRule

查询检测规则列表：查询默认检测规则信息，包含14种检测规则，默认都不开启。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    query    企业项目ID，查询所有企业项目时填写：all_granted_eps
  --os_type
    optional    string    query    操作系统类型，包含如下2种。
    - Linux
    - Windows
```

## 请求示例

```bash
hcloud HSS ListCheckFeatureRule --cli-profile=profileName --project_id=value --enterprise_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].chk_feature_id
    integer    检测特性规则ID
  data_list.[N].chk_feature_name
    string    检测特性规则标识
  data_list.[N].chk_feature_desc
    string    检测特性规则描述
  data_list.[N].os_type
    string    **参数解释**:
    策略支持的操作系统
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
      - Windows : Windows系统
      - Linux : Linux系统
    **默认取值**:
    不涉及
  data_list.[N].feature_configure
    string    检测特性规则配置信息
  data_list.[N].optional_protective_action
    integer    可选防护动作，包含如下
    -1 检测
    -2 检测并阻断/拦截
    -3 都可以
  data_list.[N].protective_action
    integer    默认防护动作，包含如下
    -1 检测
    -2 检测并阻断/拦截
  data_list.[N].editable
    integer    是否可编辑配置信息，包含如下
    -0 否
    -1 是
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "chk_feature_desc": "command's stacks in the zeroDay blackList",
      "chk_feature_id": 1,
      "chk_feature_name": "zeroDay",
      "editable": 1,
      "feature_configure": "/guiserver/rule/create;/guiserver/rule/update",
      "optional_protective_action": -2,
      "os_type": "Linux",
      "protective_action": -1
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

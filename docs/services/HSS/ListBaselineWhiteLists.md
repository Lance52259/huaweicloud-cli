# ListBaselineWhiteLists

查询基线白名单列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/whitelists`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --check_rule_name
    optional    string    query    基线检查的检查项名称
  --description
    optional    string    query    基线检查白名单备注
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --os_type
    optional    string    query    基线检查的操作系统
    - Linux
    - Windows
  --rule_type
    optional    string    query    基线检查白名单的规则范围
    - specific_host：部分主机
    - all_host：全部主机
  --tag
    optional    string    query    基线检查中检查项的检查类型
    - 访问控制
    - 服务配置
```

## 请求示例

1. 执行 `hcloud HSS ListBaselineWhiteLists --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListBaselineWhiteLists --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_rule_name": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "rule_type": "value",
    "tag": "value"
  }
}
```

```bash
hcloud HSS ListBaselineWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    基线白名单总数
  data_list.[N].id
    string    基线白名单标识
  data_list.[N].rule_type
    string    基线检查白名单的规则范围
    - specific_host：部分主机
    - all_host：全部主机
  data_list.[N].os_type
    string    基线检查的操作系统
    - Linux
    - Windows
  data_list.[N].index_version
    string    基线检查的检查项标识
  data_list.[N].check_type
    string    基线检查的基线名称
  data_list.[N].standard
    string    标准类型，包含如下:
      - cn_standard : 等保合规标准
      - hw_standard : 云安全实践标准
      - cis_standard : 通用安全标准
  data_list.[N].tag
    string    基线检查中检查项的检查类型
    - 访问控制
    - 服务配置
  data_list.[N].check_rule_name
    string    基线检查中检查项的名称
  data_list.[N].description
    string    基线白名单备注
  tag_list.[N]
    array<string>    基线检查中检查项的检查类型列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "check_rule_name": "规则：访问控制A",
      "check_type": "HCE1.1",
      "description": "基线白名单A",
      "id": "00bd5209-d8df-43af-bf91-5c0cfc965a1a",
      "index_version": "4.1",
      "os_type": "Linux",
      "rule_type": "specific_host",
      "standard": "cn_standard",
      "tag": "访问控制"
    },
    {
      "check_rule_name": "规则：服务配置B",
      "check_type": "windows2012",
      "description": "基线白名单B",
      "id": "01e7a09c-99ff-4418-b960-6b198e814c72",
      "index_version": "4.2",
      "os_type": "Windows",
      "rule_type": "all_host",
      "standard": "cn_standard",
      "tag": "服务配置"
    }
  ],
  "tag_list": [
    "访问控制",
    "服务配置"
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

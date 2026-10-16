# ListCheckRulesInfo

查询基线检查的配置检查信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/check-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cicd：cicd镜像
    - registry：仓库镜像
    
    **默认取值**:
    不涉及
  --type
    required    string    query    **参数解释**:
    类型
    **约束限制**:
    不涉及
    **取值范围**:
    - image : 镜像
    
    **默认取值**:
    不涉及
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
  --image_id
    optional    string    query    **参数解释**:
    镜像id
    **约束限制**：
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符串大小0-65535
    **默认取值**:
    不涉及
  --image_version
    optional    string    query    **参数解释**:
    镜像版本名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符串大小0-65535
    **默认取值**:
    不涉及
  --instance_id
    optional    string    query    **参数解释**:
    企业仓库实例ID，swr共享版无需使用该参数
    **约束限制**:
    不涉及
    **取值范围**:
    字符串大小0-128
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --namespace
    optional    string    query    **参数解释**:
    组织名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符串大小0-65535
    **默认取值**:
    不涉及
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --scan_result
    optional    string    query    **参数解释**:
    检测结果
    **约束限制**:
    不涉及
    **取值范围**:
      - pass：通过
      - failed：未通过
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListCheckRulesInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListCheckRulesInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "scan_result": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS ListCheckRulesInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    总数
    **取值范围**：
    最小值0，最大值2147483547
  data_list.[N].severity
    string    **参数解释**：
    风险等级
    **取值范围**：
    - Security：安全
    - Low：低危
    - Medium：中危
    - High：高危
  data_list.[N].check_name
    string    **参数解释**:
    基线名称
    **取值范围**:
    字符长度0-256
  data_list.[N].check_type
    string    **参数解释**:
    基线类型
    **取值范围**:
    字符长度0-256
  data_list.[N].standard
    string    **参数解释**:
    标准类型
    **取值范围**:
    - cn_standard：等保合规标准
    - hw_standard：华为标准
    - qt_standard：青腾标准
  data_list.[N].check_type_desc
    string    **参数解释**:
    基线描述信息
    **取值范围**:
    字符长度0-65534
  data_list.[N].check_rule_name
    string    **参数解释**:
    检查项
    **取值范围**:
    字符长度0-2048
  data_list.[N].check_rule_id
    string    **参数解释**:
    检查项ID
    **取值范围**:
    字符长度0-128
  data_list.[N].scan_result
    string    **参数解释**:
    检测结果
    **取值范围**:
    - pass：通过
    - failed：未通过
  data_list.[N].latest_scan_time
    integer    **参数解释**:
    最后一次检测时间，时间单位：毫秒（ms）
    **取值范围**:
    大小0-9223372036854775807
  data_list.[N].image_num
    integer    **参数解释**:
    受影响的镜像的数量，进行了当前基线检测的镜像数量
    **取值范围**:
    大小0-2097152
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "check_name": "xxx",
      "check_rule_id": "xxx",
      "check_rule_name": "xxx",
      "check_type": "xxx",
      "check_type_desc": "xxx",
      "image_num": 11,
      "latest_scan_time": 253,
      "scan_result": "pass",
      "severity": "High",
      "standard": "hw_standard"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

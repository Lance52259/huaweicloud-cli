# ListImageBuildCommandRisks

获取镜像构建指令风险信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/build-command-risks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
      - cicd：cicd镜像
      - registry：仓库镜像
    字符长度1-32
    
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
    optional    string    query    **参数解释**：
    镜像id
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-128位
    **默认取值**：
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
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --risk_level
    optional    string    query    **参数解释**:
    风险程度
    **约束限制**:
    不涉及
    **取值范围**:
      - critical ：严重
      - high ：高危
      - medium ：中危
      - low ：低危
    字符长度1-64
    
    **默认取值**:
    不涉及
  --risk_name
    optional    string    query    **参数解释**：
    风险名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-512位
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListImageBuildCommandRisks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageBuildCommandRisks --skeleton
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
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "risk_level": "value",
    "risk_name": "value"
  }
}
```

```bash
hcloud HSS ListImageBuildCommandRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    总数
    **取值范围**
    取值0-2147483547
  data_list.[N].latest_scan_time
    integer    **参数解释**:
    最后一次检测时间，时间单位 毫秒（ms）
    **取值范围**:
    大小0-9223372036854775807
  data_list.[N].image_num
    integer    **参数解释**:
    受影响的镜像的数量，进行了当前构建指令的镜像数量
    **取值范围**:
    大小0-2097152
  data_list.[N].risk_id
    string    **参数解释**
    风险id
    **取值范围**
    字符长度1-64位
  data_list.[N].rule_id
    string    **参数解释**
    风险检测规则id
    **取值范围**
    字符长度1-64位
  data_list.[N].risk_name
    string    **参数解释**
    风险名称
    **取值范围**
    字符长度1-512位
  data_list.[N].risk_level
    string    **参数解释**
    风险程度
    **取值范围**
    - critical：严重。
    - high：高危。
    - medium：中危。
    - low：低危。
  data_list.[N].description
    string    **参数解释**
    风险描述
    **取值范围**
    字符长度0-65534位
  data_list.[N].image_type
    string    **参数解释**
    镜像类型
    **取值范围**
    字符长度1-32位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "description": "Running containers with 'root' user can lead to a container escape situation. It is a best practice to run containers as non-root users, which can be done by adding a 'USER' statement to the Dockerfile.",
      "image_num": 1,
      "image_type": "registry",
      "latest_scan_time": 1691748641788,
      "risk_id": "ea967dad-f4bf-4dd1-8900-d15cc6025fa8",
      "risk_level": "high",
      "risk_name": "Image user should not be 'root'",
      "rule_id": "DS002"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

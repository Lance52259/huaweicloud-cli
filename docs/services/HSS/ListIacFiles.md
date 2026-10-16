# ListIacFiles

获取iac文件列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/iac/files`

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
  --scan_type
    required    string    query    **参数解释**:
    扫描方式
    **约束限制**:
    不涉及
    **取值范围**:
    - manual_scan：手动扫描
    - cicd_scan：cicd扫描
    **默认取值**:
    不涉及
  --cicd_id
    optional    string    query    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128
    **默认取值**:
    不涉及
  --cicd_name
    optional    string    query    **参数解释**:
    CI/CD名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128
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
  --file_id
    optional    string    query    **参数解释**:
    文件ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    
    **默认取值**:
    不涉及
  --file_name
    optional    string    query    **参数解释**:
    文件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-512
    
    **默认取值**:
    不涉及
  --file_type
    optional    string    query    **参数解释**:
    文件类型
    **约束限制**:
    不涉及
    **取值范围**:
    - dockerfile：Dockerfile文件
    - k8s_yaml：k8s yaml文件
    
    **默认取值**:
    不涉及
  --risky
    optional    boolean    query    **参数解释**:
    是否有风险
    **约束限制**:
    不涉及
    **取值范围**:
    - true：有风险
    - false：无风险
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListIacFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListIacFiles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cicd_id": "value",
    "cicd_name": "value",
    "enterprise_project_id": "value",
    "file_id": "value",
    "file_name": "value",
    "file_type": "value",
    "limit": 1,
    "offset": 1,
    "risky": true,
    "scan_type": "value"
  }
}
```

```bash
hcloud HSS ListIacFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    文件总数
  data_list.[N].file_id
    string    **参数解释**:
    文件ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  data_list.[N].file_name
    string    **参数解释**:
    文件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-512
    **默认取值**:
    不涉及
  data_list.[N].file_type
    string    **参数解释**:
    文件类型
    **约束限制**:
    不涉及
    **取值范围**:
    - dockerfile：Dockerfile文件
    - k8s_yaml：k8s yaml文件
    
    **默认取值**:
    不涉及
  data_list.[N].risky
    boolean    **参数解释**:
    是否有风险
    **约束限制**:
    不涉及
    **取值范围**:
    - true：有风险
    - false：无风险
    **默认取值**:
    不涉及
  data_list.[N].risk_num
    integer    风险项数量
  data_list.[N].first_scan_time
    integer    首次扫描时间
  data_list.[N].last_scan_time
    integer    最近扫描时间
  data_list.[N].upload_file_time
    integer    上传文件时间
  data_list.[N].cicd_id
    string    **参数解释**:
    cicd标识
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128
    **默认取值**:
    不涉及
  data_list.[N].cicd_name
    string    **参数解释**:
    CI/CD名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128
    **默认取值**:
    不涉及
  data_list.[N].scan_type
    string    **参数解释**:
    扫描方式
    **约束限制**:
    不涉及
    **取值范围**:
    - manual_scan：手动扫描
    - cicd_scan：cicd扫描
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "file_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
      "file_name": "fileName",
      "file_type": "k8s_yaml",
      "first_scan_time": 1745311451000,
      "last_scan_time": 1745311451000,
      "risk_num": 10,
      "risky": true,
      "upload_file_time": 1745311451000
    }
  ],
  "total_num": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

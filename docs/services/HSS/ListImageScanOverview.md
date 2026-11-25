# ListImageScanOverview

获取镜像扫描的总览

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --global_image_type
    optional    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local：本地镜像。
    - registry：仓库镜像。
    
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ListImageScanOverview --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_image_num
    integer    **参数解释**:
    镜像总数
    **取值范围**:
    最小值0，最大值2147483647
  risky_image_num
    integer    **参数解释**:
    存在风险的镜像数
    **取值范围**:
    最小值0，最大值2147483647
  vuls_num
    integer    **参数解释**:
    漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  risky_config_num
    integer    **参数解释**:
    风险配置数
    **取值范围**:
    最小值0，最大值2147483647
  malwares_num
    integer    **参数解释**:
    恶意文件数
    **取值范围**:
    最小值0，最大值2147483647
  unscanned_num
    integer    **参数解释**:
    未扫描数
    **取值范围**:
    最小值0，最大值2147483647
  scanning_task_num
    integer    **参数解释**:
    扫描中任务数
    **取值范围**:
    最小值0，最大值2147483647
  finished_task_num
    integer    **参数解释**:
    已完成任务数
    **取值范围**:
    最小值0，最大值2147483647
  latest_scan_time
    integer    **参数解释**:
    最近扫描时间，毫秒级时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  local_scanning_task_num
    integer    **参数解释**:
    本地扫描中任务数
    **取值范围**:
    最小值0，最大值2147483647
  local_finished_task_num
    integer    **参数解释**:
    本地已完成任务数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "finished_task_num": 8,
  "latest_scan_time": 1615564800000,
  "local_finished_task_num": 5,
  "local_scanning_task_num": 1,
  "malwares_num": 1,
  "risky_config_num": 3,
  "risky_image_num": 5,
  "scanning_task_num": 2,
  "total_image_num": 100,
  "unscanned_num": 10,
  "vuls_num": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

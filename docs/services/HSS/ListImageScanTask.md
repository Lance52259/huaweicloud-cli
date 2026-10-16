# ListImageScanTask

获取扫描任务列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    **参数解释**:
    任务总类型
    **约束限制**:
    不涉及
    **取值范围**:
    - image_sync：镜像同步。
    - image_scan：镜像扫描。
    
    **默认取值**:
    不涉及
  --create_time
    optional    integer    query    **参数解释**：
    任务创建时间，时间单位毫秒（ms）
    **约束限制**：
    不涉及
    **取值范围**：
    最小值0，最大值4070880000000
    **默认取值**：
    不涉及
  --end_time
    optional    integer    query    **参数解释**：
    任务结束时间，时间单位毫秒（ms）
    **约束限制**：
    不涉及
    **取值范围**：
    最小值0，最大值4070880000000
    **默认取值**：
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
  --scan_scope
    optional    integer    query    **参数解释**:
    扫描风险类型
    **约束限制**:
    不涉及
    **取值范围**:
    - 0：none。
    - 0x7fffffff：全部。
    - 0x000f0000：漏洞。
    - 0x0000f000：基线检查。
    - 0x00000f00：恶意文件。
    - 0x000000f0：敏感信息。
    - 0x0000000f：软件合规。
    
    **默认取值**:
    不涉及
  --task_id
    optional    string    query    **参数解释**：
    任务id
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --task_name
    optional    string    query    **参数解释**：
    模糊匹配任务名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --task_status
    optional    string    query    **参数解释**:
    任务情况
    **约束限制**:
    不涉及
    **取值范围**:
    - scanning：扫描中。
    - finished：完成。
    
    **默认取值**:
    不涉及
  --task_type
    optional    string    query    **参数解释**:
    任务细分类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cycle：定时扫描。
    - manual：手动扫描。
    - autoSync：定时同步。
    - manualSync：手动同步。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListImageScanTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageScanTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "global_image_type": "value",
    "limit": 1,
    "offset": 1,
    "scan_scope": 1,
    "task_id": "value",
    "task_name": "value",
    "task_status": "value",
    "task_type": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS ListImageScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].task_id
    string    **参数解释**：
    任务ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].policy_id
    string    **参数解释**：
    策略ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].task_name
    string    **参数解释**：
    任务名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].begin_time
    integer    **参数解释**：
    任务开始时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].end_time
    integer    **参数解释**：
    任务结束时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].remain_min
    integer    **参数解释**：
    任务剩余时间
    **取值范围**：
    最小值0，最大值2147483547
  data_list.[N].task_type
    string    **参数解释**：
    任务细分类型
    **取值范围**：
    - cycle：定时扫描。
    - manual：手动扫描。
    - autoSync：定时同步。
    - manualSync：手动同步。
  data_list.[N].image_type
    string    **参数解释**：
    镜像类型
    **取值范围**：
    - local：本地镜像。
    - registry：仓库镜像。
  data_list.[N].task_status
    integer    **参数解释**：
    扫描进度状态
    **取值范围**：
    - 100：扫描完成。
    - 0-100：扫描进度。
    - -1：扫描终止。
    - -2：扫描超时。
    - -3：扫描异常。
  data_list.[N].scan_scope
    integer    **参数解释**：
    扫描风险类型
    **取值范围**:
    - 0：none。
    - 0x7fffffff：全部。
    - 0x000f0000：漏洞。
    - 0x0000f000：基线检查。
    - 0x00000f00：恶意文件。
    - 0x000000f0：敏感信息。
    - 0x0000000f：软件合规。
  data_list.[N].rate_limit
    integer    **参数解释**：
    扫描限速 单位：个/h
    **取值范围**：
    最小值0，最大值1000
  data_list.[N].is_all
    boolean    **参数解释**：
    扫描全部镜像
    **取值范围**：
    - true：扫描全部镜像。
    - false：指定镜像扫描。
  data_list.[N].failed_num
    integer    **参数解释**：
    扫描失败镜像数量
    **取值范围**：
    最小值0，最大值2147483547
  data_list.[N].success_num
    integer    **参数解释**：
    扫描成功镜像数量
    **取值范围**：
    最小值0，最大值2147483547
  data_list.[N].total_num
    integer    **参数解释**：
    任务关联的镜像总数
    **取值范围**：
    最小值0，最大值2147483547
  data_list.[N].risky_num
    integer    **参数解释**：
    有漏洞风险、基线风险、恶意文件的镜像总数
    **取值范围**：
    最小值0，最大值2147483547
  data_list.[N].sync_task_type
    string    **参数解释**：
    同步任务类型
    **取值范围**：
    字符长度1-256位
  data_list.[N].failed_reason
    string    **参数解释**：
    失败原因
    **取值范围**：
    字符长度0-128位
  data_list.[N].failed_images.[N].id
    integer    **参数解释**：
    失败镜像ID
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].failed_images.[N].registry_id
    string    **参数解释**：
    镜像仓库ID
    **取值范围**：
    字符长度0-128位
  data_list.[N].failed_images.[N].registry_name
    string    **参数解释**：
    镜像仓库名称
    **取值范围**：
    字符长度0-128位
  data_list.[N].failed_images.[N].image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    字符长度0-128位
  data_list.[N].failed_images.[N].image_version
    string    **参数解释**：
    镜像版本
    **取值范围**：
    字符长度0-128位
  data_list.[N].failed_images.[N].namespace
    string    **参数解释**：
    命名空间
    **取值范围**：
    字符长度0-128位
  data_list.[N].failed_images.[N].registry_type
    string    **参数解释**：
    镜像仓库类型
    **取值范围**：
    - SwrPrivate：swr私有。
    - SwrShared：swr共享。
    - SwrEnterprise：swr企业。
    - Harbor：harbor仓库。
    - Jfrog：jfrog仓库。
    - Other：其他仓库。
  data_list.[N].failed_images.[N].failed_reason
    string    **参数解释**：
    失败原因
    **取值范围**：
    字符长度0-128位
  total_num
    integer    **参数解释**:
    任务总数
    **取值范围**:
    最小值0，最大值1000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "begin_time": 1755536448006,
      "end_time": 1755536451911,
      "failed_images": [],
      "failed_num": 0,
      "success_num": 3,
      "task_id": "d5ceaaf4-0124-4f15-b039-b8fc4b07e340",
      "task_name": "镜像资产自动同步_1755536448006",
      "task_status": 100,
      "task_type": "autoSync",
      "total_num": 3
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

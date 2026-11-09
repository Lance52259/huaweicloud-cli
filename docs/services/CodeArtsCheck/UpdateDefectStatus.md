# UpdateDefectStatus

修改检查出的缺陷的状态为已解决、已忽略

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`PUT /v2/tasks/{{task_id}}/defect-status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    任务id
  --approver
    optional    string    body    **参数解释：**
    问题忽略的审核人用户名。
    **约束限制：**
    defect_status取值为4（需打开忽略审核开关）时，必填。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --comment
    optional    string    body    **参数解释：**
    本次修改问题状态操作的备注。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --defect_id
    optional    string    body    **参数解释：**
    MergeKey，问题ID。[[查询缺陷详情](ShowTaskDefectsV2.xml)](tag:hws,hws_hk)[查询缺陷详情](tag:fcs,hcs,hcs_sm,hcs_site,hcs_sitesm)响应中的defect_id字段
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --defect_status
    optional    string    body    **参数解释：**
    问题状态。
    **约束限制：**
    [不涉及。](tag:hws,hws_hk)[状态为0、1的问题无法直接修改到状态3。](tag:fcs,hcs,hcs_sm,hcs_site,hcs_sitesm)
    **取值范围：**
    - 0：待处理。
    - 1：已解决。
    - 2：已忽略。
    [- 3：重新打开（需打开忽略审核开关）。](tag:fcs,hcs,hcs_sm,hcs_site,hcs_sitesm)
    [- 4：待审核（需打开忽略审核开关）。](tag:fcs,hcs,hcs_sm,hcs_site,hcs_sitesm)
    **默认取值：**
    不涉及。
  --ignoreType
    optional    string    body    **参数解释：**
    [忽略类型，将问题修改为待审核状态时选填。](tag:fcs,hcs,hcs_sm,hcs_site,hcs_sitesm)[废弃字段。](tag:hws,hws_hk)
    **约束限制：**
    不涉及。
    **取值范围：**
    - NO_RISK：评估无风险暂不解决。
    - FALSE_POSITIVES：纯属工具误报。
    - THIRD_PARTY：开源及第三方。
    - EFFUCUENCY_RETAIN：性能敏感保留危险函数。
    - NO_SUPPORT_INKERNEL：不支持的内核危险函数。
    - EXCLUDE_SCENES：规范例外场景。
    - COMPATIBLE_THIRD_PARTY：兼容第三方。
    **默认取值：**
    NO_RISK
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck UpdateDefectStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck UpdateDefectStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "approver": "value",
    "comment": "value",
    "defect_id": "",
    "defect_status": 1,
    "ignoreType": "value"
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck UpdateDefectStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

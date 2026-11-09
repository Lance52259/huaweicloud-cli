# UpdatePlanInfo

更新指定计划信息，支持更新里程碑、发布、迭代的属性。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v1/planservice/projects/{{project_id}}/plans/{{plan_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plan_id
    required    string    path    发布/迭代唯一ID
  --baseline
    optional    string    body    **参数解释：**
    基线状态，枚举类型
    **取值范围：**
    - baselined：已基线
    - unbaseline：未基线
    - baseline-reviewing：基线评审中
  --category
    optional    string    body    **参数解释：**
    分类，枚举类型
    **取值范围：**
    - PI：发布
    - Iteration：迭代
    - PlanMilestone：里程碑
  --created_by
    optional    string    body    **参数解释：**
    创建人Id
    **取值范围：**
    不涉及
  --created_date
    optional    integer    body    **参数解释：**
    创建时间，unix时间戳，单位：毫秒
    **取值范围：**
    不涉及
  --description
    optional    string    body    **参数解释：**
    描述
    **取值范围：**
    不涉及
  --id
    optional    string    body    **参数解释：**
    id（发布、迭代、里程碑的id）
    **取值范围：**
    不涉及
  --modified_by
    optional    string    body    **参数解释：**
    最近更新人Id
    **取值范围：**
    不涉及
  --owner
    optional    string    body    **参数解释：**
    责任人ID
    **取值范围：**
    不涉及
  --parent_id
    optional    string    body    **参数解释：**
    父工作项id
    **取值范围：**
    不涉及
  --plan_end_date
    optional    string    body    **参数解释：**
    计划完成时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  --plan_start_date
    optional    string    body    **参数解释：**
    计划开始时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  --state
    optional    string    body    **参数解释：**
    作废标识，枚举类型。
    **取值范围：**
    - 正在工作：可正常操作的发布
    - 作废：软删除后的发布，可在回收站恢复
    - 删除：彻底删除后的发布，无法恢复
  --status
    optional    string    body    **参数解释：**
    发布/迭代的状态，枚举类型。
    **取值范围：**
    - planned：发布/计划未开始
    - going：发布/计划进行中
    - ended：发布/计划已结束
  --title
    optional    string    body    **参数解释：**
    标题
    **取值范围：**
    不涉及
  --workload
    optional    string    body    **参数解释：**
    预估工作量
    **取值范围：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan UpdatePlanInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdatePlanInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "baseline": "baselined",
    "category": "Iteration",
    "created_by": "a360371833bf4c558f796fd707b44daf",
    "created_date": 1706845715000,
    "description": "描述",
    "id": 956200745322848257,
    "modified_by": "a360371833bf4c558f796fd707b44daf",
    "owner": "a360371833bf4c558f796fd707b44daf",
    "parent_id": 956239067176935424,
    "plan_end_date": "2022-12-31",
    "plan_start_date": "2022-12-08",
    "state": "正在工作",
    "status": "ended",
    "title": "IR-01",
    "workload": "string"
  },
  "path": {
    "plan_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan UpdatePlanInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：操作成功
    - error：操作失败
  message
    string    **参数解释**：
    提示信息。
    **取值范围**：
    不涉及。
  result.id
    string    **参数解释：**
    发布、迭代、里程碑的ID
    **取值范围：**
    不涉及
  result.title
    string    **参数解释：**
    标题
    **取值范围：**
    不涉及
  result.category
    string    **参数解释：**
    分类，枚举类型
    **取值范围：**
    - PI：发布
    - Iteration：迭代
    - PlanMilestone：里程碑
  result.description
    string    **参数解释：**
    描述
    **取值范围：**
    不涉及
  result.state
    string    **参数解释：**
    作废标识，枚举类型。
    **取值范围：**
    - 正在工作：可正常操作的发布。
    - 作废：软删除后的发布。
    - 删除：彻底删除后的发布。
  result.status
    string    **参数解释：**
    发布/迭代的状态，枚举类型。
    **取值范围：**
    - planned：发布/计划未开始
    - going：发布/计划进行中
    - ended：发布/计划已结束
  result.created_by
    string    **参数解释：**
    创建人ID
    **取值范围：**
    不涉及
  result.modified_by
    string    **参数解释：**
    最近更新人ID。
    **取值范围：**
    不涉及
  result.plan_start_date
    integer    **参数解释：**
    计划开始时间，unix时间戳，单位：毫秒。
    **取值范围：**
    不涉及
  result.plan_end_date
    integer    **参数解释：**
    计划完成时间，unix时间戳，单位：毫秒。
    **取值范围：**
    不涉及
  result.created_date
    integer    **参数解释：**
    创建时间，unix时间戳，单位：毫秒
    **取值范围：**
    不涉及
  result.parent_id
    string    **参数解释：**
    父计划ID，当计划类型为迭代(Iteration)时，用于指定所属的发布计划。
    **取值范围：**
    长度为18~19个字符的数字字符串。
  result.baseline
    string    **参数解释：**
    基线状态，枚举类型，标识计划是否已纳入基线管理。
    **取值范围：**
    - baselined：已基线
    - unbaseline：未基线
    - ""：未基线
  result.workload
    string    **参数解释：**
    预估工作量，用于标识计划所需的人力或时间投入，单位人/天。
    **取值范围：**
    最大长度11个字符。
  result.owner
    string    **参数解释：**
    责任人ID，标识计划的负责人。
    **取值范围：**
    长度为32位的字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": {
    "baseline": "string",
    "category": "string",
    "children": [
      null
    ],
    "created_by": "string",
    "created_date": 0,
    "description": "string",
    "id": "string",
    "modified_by": "string",
    "owner": "string",
    "parent_id": "string",
    "plan_end_date": 0,
    "plan_start_date": 0,
    "state": "string",
    "status": "string",
    "title": "string",
    "workload": "string"
  },
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

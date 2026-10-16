# ListPlan

发布/迭代计划列表查询

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/planservice/projects/{{project_id}}/plans/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_word
    optional    string    query    **参数解释：**
    发布/迭代名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --updated_time_interval
    optional    string    query    **参数解释：**
    更新发布/迭代时间，unix时间戳，单位：毫秒 
    样例：1576114296000,1576114396000
    **约束限制：**
     起止时间均为13位的时间戳字符串，使用英文逗号分割。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud ProjectMan ListPlan --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：查询计划列表成功
    - error：查询计划列表失败
  message
    string    **参数解释**：
    提示信息。
    **取值范围**：
    不涉及。
  result.[N].id
    string    **参数解释：**
    发布、迭代、里程碑的ID
    **取值范围：**
    不涉及
  result.[N].title
    string    **参数解释：**
    标题
    **取值范围：**
    不涉及
  result.[N].category
    string    **参数解释：**
    分类，枚举类型
    **取值范围：**
    - PI：发布
    - Iteration：迭代
    - PlanMilestone：里程碑
  result.[N].description
    string    **参数解释：**
    描述
    **取值范围：**
    不涉及
  result.[N].state
    string    **参数解释：**
    作废标识，枚举类型。
    **取值范围：**
    - 正在工作：可正常操作的发布。
    - 作废：软删除后的发布。
    - 删除：彻底删除后的发布。
  result.[N].status
    string    **参数解释：**
    发布/迭代的状态，枚举类型。
    **取值范围：**
    - planned：发布/计划未开始
    - going：发布/计划进行中
    - ended：发布/计划已结束
  result.[N].created_by
    string    **参数解释：**
    创建人ID
    **取值范围：**
    不涉及
  result.[N].modified_by
    string    **参数解释：**
    最近更新人ID。
    **取值范围：**
    不涉及
  result.[N].plan_start_date
    integer    **参数解释：**
    计划开始时间，unix时间戳，单位：毫秒。
    **取值范围：**
    不涉及
  result.[N].plan_end_date
    integer    **参数解释：**
    计划完成时间，unix时间戳，单位：毫秒。
    **取值范围：**
    不涉及
  result.[N].created_date
    integer    **参数解释：**
    创建时间，unix时间戳，单位：毫秒
    **取值范围：**
    不涉及
  result.[N].parent_id
    string    **参数解释：**
    父计划ID，当计划类型为迭代(Iteration)时，用于指定所属的发布计划。
    **取值范围：**
    长度为18~19个字符的数字字符串。
  result.[N].baseline
    string    **参数解释：**
    基线状态，枚举类型，标识计划是否已纳入基线管理。
    **取值范围：**
    - baselined：已基线
    - unbaseline：未基线
    - ""：未基线
  result.[N].workload
    string    **参数解释：**
    预估工作量，用于标识计划所需的人力或时间投入，单位人/天。
    **取值范围：**
    最大长度11个字符。
  result.[N].owner
    string    **参数解释：**
    责任人ID，标识计划的负责人。
    **取值范围：**
    长度为32位的字符串。
  page.page
    integer    **参数解释：**
    页码
    **取值范围：**
    不涉及
  page.size
    integer    **参数解释：**
    分页数量
    **取值范围：**
    不涉及
  page.count
    integer    **参数解释：**
    当前页数量
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "page": "string",
  "result": [
    {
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
    }
  ],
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

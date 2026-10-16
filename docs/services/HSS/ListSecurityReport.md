# ListSecurityReport

查询报告总览页列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/report/report-list`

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
  --report_category
    optional    string    query    **参数解释**:
    "报告类别(不传默认是全部)"
     **约束限制**:
     不涉及
     **取值范围**:
     - daily_report：安全日报
     - weekly_report：安全周报
     - monthly_report：安全月报
     - custom_report：自定义报告
     **默认取值**:
     不涉及，不传默认是全部
```

## 请求示例

1. 执行 `hcloud HSS ListSecurityReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListSecurityReport --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "report_category": "value"
  }
}
```

```bash
hcloud HSS ListSecurityReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].report_id
    integer    **参数解释**:
    报告ID
    **取值范围**:
    字符长度10-2147483647位
  data_list.[N].report_sub_id
    integer    **参数解释**:
    报告子ID
    **取值范围**:
    字符长度10-2147483647位
  data_list.[N].default_report
    boolean    **参数解释**:
    是否是默认的，默认的不能删除
    **取值范围**:
    - true ：是。
    - false ：否。
  data_list.[N].latest_create_time
    integer    **参数解释**：
    最近生成时间，毫秒(如果返回值为null，代表暂未生成)
    **取值范围**:
    不涉及
  data_list.[N].report_name
    string    **参数解释**:
    报告名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].report_category
    string    **参数解释**:
    报告类别
    **取值范围**:
    - daily_report：安全日报
    - weekly_report：安全周报
    - monthly_report：安全月报
    - custom_report：自定义报告
  data_list.[N].report_status
    string    **参数解释**:
    报告开启状态
    **取值范围**:
      - opened：开启
      - closed：关闭
  data_list.[N].report_create_time
    integer    **参数解释**：
    报告创建时间
    **取值范围**:
    不涉及
  data_list.[N].sending_period
    string    **参数解释**:
    报告发送的时间段
    **取值范围**:
      - morning：代表0点到6点
      - noon：代表6点到12点
      - afternoon：代表12点到18点
      - evening：代表18点到24点
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "default_report": true,
      "latest_create_time": 1782866705120,
      "report_category": "monthly_report",
      "report_create_time": 1685332800544,
      "report_id": 62,
      "report_name": "default monthly security report",
      "report_status": "opened",
      "report_sub_id": 1873630,
      "sending_period": "noon"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

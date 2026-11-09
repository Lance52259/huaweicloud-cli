# UpdateReport

更新报告

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/{{report_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_id
    required    string    path    报告ID
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --binding_wizard
    required    string    body    报告页面内容
  --report_name
    required    string    body    报告名称
  --cc
    optional    string    body    抄送人
  --content
    optional    string    body    邮件内容
  --frequency
    optional    string    body    报告发送频率，daily，monthly，weekly
  --language
    optional    string    body    语言
  --layout_id
    optional    string    body    布局id
  --notification_task
    optional    string    body    通知任务id
  --report_file_type
    optional    string    body    报告类型，支持图片、pdf、html
  --report_id
    optional    string    body    报告Id
  --report_period
    optional    string    body    报告周期 weekly, daily, annual, monthly
  --report_range.end
    optional    string    body    终止时间
  --report_range.start
    optional    string    body    起始时间
  --report_rule_infos.[N].end_time.day
    optional    integer    body    报告统计周期的日期，前一天为-1，当天为0
  --report_rule_infos.[N].end_time.month
    optional    integer    body    报告统计周期的日期，上一月为-1，本月为0
  --report_rule_infos.[N].end_time.time
    optional    string    body    报告统计周期的结束，具体时间，时分秒格式
  --report_rule_infos.[N].end_time.week
    optional    integer    body    报告统计周期的日期，前一周为-1，本周为0
  --report_rule_infos.[N].rule
    optional    string    body    报告发送任务cron表达式
  --report_rule_infos.[N].rule_end
    optional    string    body    报告发送任务启动截止时间
  --report_rule_infos.[N].start_time.day
    optional    integer    body    报告统计周期的日期，前一天为-1，当天为0
  --report_rule_infos.[N].start_time.month
    optional    integer    body    报告统计周期的日期，上一月为-1，本月为0
  --report_rule_infos.[N].start_time.time
    optional    string    body    报告统计周期的开始，具体时间，时分秒格式
  --report_rule_infos.[N].start_time.week
    optional    integer    body    报告统计周期的日期，前一周为-1，本周为0
  --status
    optional    string    body    报告状态 enable, disable
  --subject
    optional    string    body    备注
  --timezone
    optional    string    body    信息
  --title
    optional    string    body    邮件标题
  --to
    optional    string    body    收件人
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateReport/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateReport/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "binding_wizard": "{\"binding_buttons\":[],\"boa_version\":\"v4\",\"create_time\":\"2025-08-11T16:27:11Z+0800\",\"creator_id\":\"\",\"creator_name\":\"\",\"description\":\"\",\"en_description\":\"\",\"en_name\":\"\",\"env_params\":{\"is_broadcast\":false,\"params_list\":[]},\"id\":\"24c09d64-8760-46bc-a888-fb496ae5641c\",\"is_binding\":false,\"is_default\":null,\"modifier_id\":\"b40b54b1f27a4224aa0c95ede5b5a46a\",\"modifier_name\":\"l00644738\",\"name\":\"baogao\",\"project_id\":\"15645222e8744afa985c93dab6341da6\",\"update_time\":\"2025-08-11T16:27:33Z+0800\",\"version\":\"25.8.0\",\"wizard_bg_setting\":{\"bgWidth\":2560,\"bgHeight\":1440,\"bgColor\":\"#ffffff\",\"bgImg\":\"\",\"bgPositionX\":\"center\",\"bgPositionY\":\"center\",\"bgPosition\":\"center center\",\"bgRepeat\":\"no-repeat\",\"bgSize\":\"cover\",\"overflow\":\"visible\",\"screenStretch\":\"origin\",\"useFlex\":false,\"padding\":{\"useAll\":true,\"all\":0,\"top\":0,\"left\":0,\"bottom\":0,\"right\":0}},\"wizard_json\":\"[{\\\"id\\\":\\\"\\\",\\\"elementId\\\":\\\"boa-element-table-uuid1754900847297\\\",\\\"elementType\\\":\\\"table\\\",\\\"elementName\\\":\\\"excel\\\",\\\"elementFixed\\\":false,\\\"elementStyle\\\":{\\\"size\\\":{\\\"width\\\":758,\\\"height\\\":240},\\\"position\\\":{\\\"x\\\":70,\\\"y\\\":73},\\\"overflow\\\":\\\"auto\\\",\\\"carousel\\\":{\\\"isSupportedCarousel\\\":false,\\\"timeBreak\\\":3},\\\"showPageMark\\\":false,\\\"headerColor\\\":\\\"default\\\",\\\"splitColor\\\":\\\"default\\\",\\\"oddColor\\\":\\\"default\\\",\\\"evenColor\\\":\\\"default\\\",\\\"fontColor\\\":\\\"default\\\",\\\"bodyColor\\\":\\\"default\\\",\\\"listViewInfo\\\":{\\\"id\\\":\\\"boa-grid-kit-init-id\\\",\\\"rowsDataUniqueKey\\\":\\\"id\\\",\\\"isSupportedPagination\\\":true,\\\"isSupportedTree\\\":false,\\\"pageSize\\\":{\\\"options\\\":[5,10,20,50,100],\\\"size\\\":5},\\\"pagination\\\":{\\\"total\\\":3,\\\"currentPage\\\":1,\\\"isBackendPagination\\\":true,\\\"isHideTotalNumber\\\":false,\\\"isHideLastPage\\\":false},\\\"isSupportedSearch\\\":false,\\\"isSupportedRefresh\\\":false,\\\"isSupportedPreference\\\":false,\\\"exportType\\\":null,\\\"rowSelection\\\":null},\\\"mode\\\":\\\"normal\\\"},\\\"elementData\\\":{\\\"dataGetter\\\":{\\\"eventEmit\\\":false,\\\"path\\\":\\\"\\\",\\\"type\\\":\\\"mock\\\",\\\"config\\\":{\\\"mock\\\":[{\\\"result\\\":{\\\"datarows\\\":[[\\\"col1data1\\\",\\\"col2data1\\\",\\\"col3data1\\\"],[\\\"col1data2\\\",\\\"col2data2\\\",\\\"col3data2\\\"],[\\\"col1data3\\\",\\\"col2data3\\\",\\\"col3data3\\\"]],\\\"labels\\\":[\\\"data_1\\\",\\\"data_2\\\",\\\"data_3\\\"]},\\\"status\\\":\\\"SUCCESS\\\"}]},\\\"autoUpdate\\\":false,\\\"updateInterval\\\":60000},\\\"dataTransformer\\\":{\\\"func\\\":\\\"/**\\\\n* @param sourceData\\\\n*/\\\\nfunction converter(sourceData) {\\\\n    return sourceData;\\\\n}\\\",\\\"isOverride\\\":false},\\\"dataMapper\\\":{\\\"colDefs\\\":[{\\\"headerName\\\":\\\"col1\\\",\\\"field\\\":\\\"data_1\\\",\\\"isEditable\\\":false,\\\"isCopyable\\\":false,\\\"sortable\\\":false},{\\\"headerName\\\":\\\"col2\\\",\\\"field\\\":\\\"data_2\\\",\\\"isEditable\\\":false,\\\"isCopyable\\\":false,\\\"sortable\\\":false},{\\\"headerName\\\":\\\"col3\\\",\\\"field\\\":\\\"data_3\\\",\\\"isEditable\\\":false,\\\"isCopyable\\\":false,\\\"sortable\\\":false}]}},\\\"elementInteract\\\":{\\\"beLinkaged\\\":{\\\"conditions\\\":[],\\\"finalConditon\\\":\\\"\\\",\\\"linkWay\\\":\\\"show\\\"},\\\"linkageOther\\\":{},\\\"jumpConfig\\\":{\\\"show\\\":false,\\\"jumpTarget\\\":\\\"\\\",\\\"jumpWay\\\":\\\"route\\\",\\\"params\\\":[],\\\"buttonName\\\":\\\"test\\\"}},\\\"displayShow\\\":true}]\",\"workspace_id\":\"8b0dd7e1-9601-44fa-a3ab-ab57df08c47a\"}",
    "cc": "xx@xxx.com",
    "content": "content",
    "frequency": "daily",
    "language": "zh-CN",
    "layout_id": "aa7b6b904d794e228e6b65b19af4bcbd",
    "notification_task": "b6940c3beee4413381be3f257ab6fb2d",
    "report_file_type": "pdf",
    "report_id": "aa7b6b904d794e228e6b65b19af4bcbd",
    "report_name": "report",
    "report_period": "weekly",
    "report_range": {
      "end": "1662900406296",
      "start": "1662900406296"
    },
    "report_rule_infos": [
      {
        "end_time": {
          "day": -1,
          "month": -1,
          "time": "23:59:59",
          "week": -1
        },
        "rule": "59 59 23 1/1 * ?",
        "rule_end": "23:59:59",
        "start_time": {
          "day": -1,
          "month": -1,
          "time": "23:59:59",
          "week": -1
        }
      }
    ],
    "status": "enable",
    "subject": "sunject",
    "timezone": "Asia/Shanghai",
    "title": "tittle",
    "to": "xx@xxx.com"
  },
  "path": {
    "project_id": "value",
    "report_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateReport/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    响应示例
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"success"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

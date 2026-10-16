# UpdateDashboard

修改监控看板

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/dashboards/{{dashboard_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dashboard_id
    required    string    path    **参数解释**:
    监控看板id
    **约束限制**:
    不涉及。
    **取值范围**:
    以db开头，包含22个字母和数字，长度为24个字符
    **默认取值**:
    不涉及。
  --dashboard_name
    optional    string    body    **参数解释**
    自定义监控看板名称
    **约束限制**
    不涉及
    **取值范围**
    字符串包含中文字符，字母，数字，下划线（_），横线（-）长度为[1,128]个字符
    **默认取值**
    不涉及
  --extend_info.display_time
    optional    integer    body    **参数解释**
    展示时间
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - 0 自定义时间
    - 5 5分钟
    - 15 15分钟
    - 30 30分钟
    - 60 1小时
    - 120 2小时
    - 180 3小时
    - 720 12小时
    - 1440 24小时
    - 10080 7天
    - 43200 30天
    **默认取值**
    不涉及
  --extend_info.enable_legend
    optional    boolean    body    **参数解释**
    是否开启图例
    **约束限制**
    不涉及
    **取值范围**
    - true 是
    - false 否
    **默认取值**
    不涉及
  --extend_info.enable_screen_auto_play
    optional    boolean    body    **参数解释**
    监控大屏是否自动切换
    **约束限制**
    不涉及
    **取值范围**
    - true 是
    - false 否
    **默认取值**
    不涉及
  --extend_info.filter
    optional    string    body    **参数解释**
    表示指标聚合方式
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - average 平均值
    - min 最小值
    - max 最大值
    - sum 求和值
    **默认取值**
    不涉及
  --extend_info.from
    optional    integer    body    **参数解释**
    开始时间
    **约束限制**
    不涉及
    **取值范围**
    时间戳取值为[0,9999999999999]
    **默认取值**
    不涉及
  --extend_info.full_screen_widget_num
    optional    integer    body    **参数解释**
    大屏展示视图数量
    **约束限制**
    可以取的值必须与console页面可选值保持一致
    **取值范围**
    视图数量为[0,65535]
    **默认取值**
    不涉及
  --extend_info.period
    optional    string    body    **参数解释**
    表示指标聚合周期
    **约束限制**
    不涉及
    **取值范围**
    - 1 原始值
    - 60 一分钟
    - 300 5分钟
    - 1200 20分钟
    - 3600 1小时
    - 14400 4小时
    - 86400 1天
    **默认取值**
    不涉及
  --extend_info.refresh_time
    optional    integer    body    **参数解释**
    刷新时间
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - 0 不刷新
    - 10 10秒
    - 60 1分钟
    - 300 5分钟
    - 1200 20分钟
    **默认取值**
    不涉及
  --extend_info.screen_color
    optional    string    body    **参数解释**
    监控大屏背景颜色
    **约束限制**
    不涉及
    **取值范围**
    背景颜色长度最长为100个字符
    **默认取值**
    不涉及
  --extend_info.time_interval
    optional    integer    body    **参数解释**
     监控大屏自动切换时间间隔
     **约束限制**
     不涉及
     **取值范围**
     枚举值：
     - 10000 10秒
     - 30000 30秒
     - 60000 1分钟
     **默认取值**
     不涉及
  --extend_info.to
    optional    integer    body    **参数解释**
    结束时间
    **约束限制**
    不涉及
    **取值范围**
    时间戳取值为[0,9999999999999]
    **默认取值**
    不涉及
  --is_favorite
    optional    boolean    body    **参数解释**
    监控看板是否标记收藏
    **约束限制**
    不涉及
    **取值范围**
    - true 收藏
    - false 未收藏
    **默认取值**
    不涉及
  --row_widget_num
    optional    integer    body    **参数解释**
    监控视图展示模式
    **约束限制**
    不涉及
    **取值范围**
    - 0 自定义坐标
    - 1 每行一个
    - 2 每行两个
    - 3 每行三个
    - 4 每行四个
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud CES UpdateDashboard/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES UpdateDashboard/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dashboard_name": "value",
    "extend_info": {
      "display_time": 1,
      "enable_legend": true,
      "enable_screen_auto_play": true,
      "filter": "value",
      "from": 1,
      "full_screen_widget_num": 1,
      "period": "value",
      "refresh_time": 1,
      "screen_color": "value",
      "time_interval": 1,
      "to": 1
    },
    "is_favorite": true,
    "row_widget_num": 1
  },
  "path": {
    "dashboard_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CES UpdateDashboard/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

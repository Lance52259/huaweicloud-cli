# ShowTasks

获取网站漏洞扫描任务详情

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/webscan/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    任务ID
```

## 请求示例

```bash
hcloud CodeArtsInspector ShowTasks/v3 --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_name
    string    任务名称
  url
    string    待扫描的目标网址
  task_type
    string    扫描任务类型:
      * normal - 普通任务
      * monitor - 监测任务
  task_id
    string    任务ID
  domain_name
    string    网站域名
  task_settings.timer
    string    普通任务的定时启动时间
  task_settings.trigger_time
    string    监测任务的定时触发时间
  task_settings.task_period
    string    监测任务的定时触发周期:
      * everyday - 每日
      * threedays - 每三天
      * everyweek - 每星期
      * everymonth - 每月
  task_settings.task_config.scan_mode
    string    扫描模式:
      * fast - 快速扫描
      * normal - 标准扫描
      * deep - 深度扫描
  task_settings.task_config.port_scan
    boolean    是否进行端口扫描
  task_settings.task_config.weak_pwd_scan
    boolean    是否进行弱密码扫描
  task_settings.task_config.cve_check
    boolean    是否进行CVE漏洞扫描
  task_settings.task_config.text_check
    boolean    是否进行网站内容合规文字检测
  task_settings.task_config.picture_check
    boolean    是否进行网站内容合规图片检测
  task_settings.task_config.malicious_code
    boolean    是否进行网站挂马检测
  task_settings.task_config.malicious_link
    boolean    是否进行链接健康检测（死链、暗链、恶意外链）
  create_time
    string    创建任务的时间
  start_time
    string    任务启动的时间
  end_time
    string    任务结束的时间
  task_status
    string    任务状态:
      * running - 正在运行
      * success - 成功
      * canceled - 已取消
      * waiting - 正在等待
      * ready - 已就绪，排队中
      * failure - 失败
  schedule_status
    string    监测任务状态:
      * running - 正在运行
      * waiting - 正在等待
      * finished - 已完成
  progress
    integer    任务进度
  reason
    string    任务状态描述
  pack_num
    integer    包总数
  score
    integer    安全分数
  safe_level
    string    安全等级:
      * safety - 安全
      * average - 中风险
      * highrisk - 高风险
  statistics.high
    integer    高危漏洞数
  statistics.middle
    integer    中危漏洞数
  statistics.low
    integer    低危漏洞数
  statistics.hint
    integer    提示危漏洞数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2021-09-18 16:26:24",
  "domain_name": "127.0.0.1:8080",
  "end_time": "2021-09-18 17:00:00",
  "pack_num": 5,
  "progress": 100,
  "reason": "Successful. Your website is very safe!",
  "safe_level": "safety",
  "score": 100,
  "start_time": "2021-09-18 16:26:24",
  "statistics": {
    "high": 0,
    "hint": 0,
    "low": 0,
    "middle": 0
  },
  "task_id": "017281b97c9845b08174895992ba179643028",
  "task_name": "测试任务1",
  "task_settings": {
    "task_config": {
      "cve_check": false,
      "malicious_code": false,
      "malicious_link": false,
      "picture_check": false,
      "port_scan": false,
      "scan_mode": "normal",
      "text_check": false,
      "weak_pwd_scan": false
    }
  },
  "task_status": "success",
  "task_type": "normal",
  "url": "https://127.0.0.1:8080"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

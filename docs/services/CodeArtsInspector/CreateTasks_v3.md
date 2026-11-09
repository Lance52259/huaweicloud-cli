# CreateTasks

创建网站漏洞扫描任务并启动

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/webscan/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --upgrade
    optional    boolean    query    是否将本次扫描升级为专业版规格（￥99.00/次）
  --task_name
    required    string    body    任务名称
  --url
    required    string    body    待扫描的目标网址
  --task_config.cve_check
    optional    boolean    body    是否进行CVE漏洞扫描
  --task_config.malicious_code
    optional    boolean    body    是否进行网站挂马检测
  --task_config.malicious_link
    optional    boolean    body    是否进行链接健康检测（死链、暗链、恶意外链）
  --task_config.picture_check
    optional    boolean    body    是否进行网站内容合规图片检测
  --task_config.port_scan
    optional    boolean    body    是否进行端口扫描
  --task_config.scan_mode
    optional    string    body    扫描模式:
      * fast - 快速扫描
      * normal - 标准扫描
      * deep - 深度扫描
  --task_config.text_check
    optional    boolean    body    是否进行网站内容合规文字检测
  --task_config.weak_pwd_scan
    optional    boolean    body    是否进行弱密码扫描
  --task_period
    optional    string    body    监测任务的定时触发周期:
      * everyday - 每日
      * threedays - 每三天
      * everyweek - 每星期
      * everymonth - 每月
  --task_type
    optional    string    body    扫描任务类型:
      * normal - 普通任务
      * monitor - 监测任务
  --timer
    optional    string    body    普通任务的定时启动时间
  --trigger_time
    optional    string    body    监测任务的定时触发时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsInspector CreateTasks/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector CreateTasks/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "task_config": {
      "cve_check": true,
      "malicious_code": true,
      "malicious_link": true,
      "picture_check": true,
      "port_scan": true,
      "scan_mode": "fast",
      "text_check": true,
      "weak_pwd_scan": true
    },
    "task_name": "测试任务1",
    "task_period": "everyday",
    "task_type": "normal",
    "timer": "2021-09-18 16:26:24",
    "trigger_time": "2021-09-18 16:26:24",
    "url": "https://127.0.0.1:8080"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "upgrade": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsInspector CreateTasks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info_code
    string    状态码:
      * success - 成功
      * failure - 失败
  info_description
    string    返回的提示信息
  task_id
    string    任务ID
  task_status
    string    任务状态:
      * running - 正在运行
      * success - 成功
      * canceled - 已取消
      * waiting - 正在等待
      * ready - 已就绪，排队中
      * failure - 失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info_code": "success",
  "info_description": "Operation succeeded",
  "task_id": "017281b97c9845b08174895992ba179643028",
  "task_status": "running"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

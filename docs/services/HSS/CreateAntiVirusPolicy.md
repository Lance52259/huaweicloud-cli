# CreateAntiVirusPolicy

创建自定义查杀策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/antivirus/policy`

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
  --action
    required    string    body    **参数解释**:
    处置动作
    **取值范围**:
    - auto：自动处置
    - manual：人工处置
  --file_types.[N]
    required    array<integer>    body    文件类型集合型，包含如下:
      - 0 ：全部
      - 1 : 可执行
      - 2 : 压缩
      - 3 : 脚本
      - 4 : 文档
      - 5 : 图片
      - 6 : 音视频
  --host_ids.[N]
    required    array<string>    body    策略管理主机列表
  --policy_name
    required    string    body    策略名称
  --start_type
    required    string    body    **参数解释**：
    启动类型
    **取值范围**：
    包含如下
      - now：立即启动
      - later：稍后启动
      - period：周期启动
  --whether_paid_task
    required    boolean    body    此次扫描任务是否付费
  --ignore_dir
    optional    string    body    排除目录，多个用;分隔
  --scan_dir
    optional    string    body    扫描目录，多个用;分隔
  --scan_hour
    optional    integer    body    扫描小时数（仅启动类型为period时有值）
  --scan_minute
    optional    integer    body    扫描分钟数（仅启动类型为period时有值）
  --scan_period
    optional    string    body    启动类型，包含如下:
      - day ：每天
      - week : 每周
      - month : 每月
  --scan_period_date
    optional    integer    body    扫描周期日期（1-28；扫描周期为week时，1-7代表周日至周六；扫描周期为month时，1-28代表每月1日到28日）
  --scan_time
    optional    integer    body    扫描时间戳，毫秒（仅启动类型为later时有值）
  --scan_type
    optional    string    body    **参数解释**：
    任务类型
    **取值范围**：
    包含如下:
      - quick ：快速扫描
      - full : 全盘扫描
      - custom : 自定义扫描
  --task_id
    optional    string    body    **参数解释**：
    任务ID
    **取值范围**:
    字符长度1-64位
  --timezone_offset
    optional    integer    body    时区偏移量（仅启动类型为period时有值，单位：分钟）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateAntiVirusPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateAntiVirusPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "auto",
    "file_types": [
      {}
    ],
    "host_ids": [
      {}
    ],
    "ignore_dir": "/root",
    "policy_name": "string",
    "scan_dir": "/root",
    "scan_hour": 16,
    "scan_minute": 56,
    "scan_period": "day",
    "scan_period_date": 1,
    "scan_time": 1615564800000,
    "scan_type": "quick",
    "start_type": "now",
    "task_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
    "timezone_offset": -480,
    "whether_paid_task": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS CreateAntiVirusPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**：
    任务ID
    **取值范围**:
    字符长度1-64位
  policy_id
    string    **参数解释**:
    策略ID
    **取值范围**:
    字符长度1-64位
  result
    boolean    **参数解释**
    是否全部成功
    **取值范围**
    true: 是
    false: 否
  fail_reasons.[N].reason
    string    **参数解释**
    原因
    **取值范围**
    长度1-100
  fail_reasons.[N].host_id
    string    **参数解释**
    主机ID
    **取值范围**
    长度1-64
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fail_reasons": [
    {
      "host_id": "xxx",
      "reason": "xxx"
    }
  ],
  "policy_id": "xxx",
  "result": true,
  "task_id": "xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

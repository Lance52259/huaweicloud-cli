# ListAntiVirusPolicy

查询自定义查杀策略列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/antivirus/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    必填
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    0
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
  --policy_name
    optional    string    query    策略名称
  --scan_type
    optional    string    query    **参数解释**:
    任务类型
    **约束限制**:
    不涉及
    **取值范围**:
    - quick ：快速扫描
    - full：全盘扫描
    - custom : 自定义扫描
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAntiVirusPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAntiVirusPolicy --skeleton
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
    "policy_name": "value",
    "scan_type": "value"
  }
}
```

```bash
hcloud HSS ListAntiVirusPolicy --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].policy_id
    string    策略ID
  data_list.[N].policy_name
    string    策略名称
  data_list.[N].start_type
    string    **参数解释**：
    启动类型
    **取值范围**：
    包含如下
      - now：立即启动
      - later：稍后启动
      - period：周期启动
  data_list.[N].scan_period
    string    启动类型，包含如下:
      - day ：每天
      - week : 每周
      - month : 每月
  data_list.[N].scan_period_date
    integer    扫描周期日期（1-28；扫描周期为week时，1-7代表周日至周六；扫描周期为month时，1-28代表每月1日到28日）
  data_list.[N].scan_time
    integer    扫描时间戳，毫秒（仅启动类型为later时有值）
  data_list.[N].scan_hour
    integer    扫描小时数（仅启动类型为period时有值）
  data_list.[N].scan_minute
    integer    扫描分钟数（仅启动类型为period时有值）
  data_list.[N].next_start_time
    integer    下次启动时间，毫秒
  data_list.[N].scan_dir
    string    扫描目录，多个用;分隔
  data_list.[N].ignore_dir
    string    排除目录，多个用;分隔
  data_list.[N].action
    string    **参数解释**:
    处置动作
    **取值范围**:
    - auto：自动处置
    - manual：人工处置
  data_list.[N].invalidate
    boolean    失效，包含如下:
      - true ：是
      - false ：否
  data_list.[N].host_num
    integer    **参数解释**:
    影响主机数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].host_info_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_info_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_info_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].host_info_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].host_info_list.[N].asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].whether_paid_task
    boolean    此次扫描任务是否付费
  data_list.[N].file_type_list.[N]
    array<integer>    文件类型，包含如下:
      - 0 ：全部
      - 1 : 可执行
      - 2 : 压缩
      - 3 : 脚本
      - 4 : 文档
      - 5 : 图片
      - 6 : 音视频
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "action": "manual",
      "file_type_list": [
        1,
        2,
        3,
        4,
        6
      ],
      "host_info_list": [],
      "host_num": 0,
      "ignore_dir": "/test",
      "invalidate": true,
      "next_start_time": 1737538800000,
      "policy_id": "16***0dc-94cb-4ca3-9087-06***cd168c1",
      "policy_name": "自定义查杀-20240418173443",
      "scan_dir": "",
      "scan_hour": 17,
      "scan_minute": 40,
      "scan_period": "day",
      "scan_period_date": 1,
      "start_type": "period",
      "whether_paid_task": false
    }
  ],
  "total_num": 85
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowRaspServerDetail

查询防护服务器java应用详情：查询防护服务器的java应用状态列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/servers/{{host_id}}/applications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    服务器ID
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
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --app_protect_status
    optional    integer    query    java单个应用防护状态，包含如下3种。
    - 0 ：未防护。
    - 1 ：防护失败。
    - 2 ：防护成功。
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
  --keyword
    optional    string    query    搜索关键词
```

## 请求示例

1. 执行 `hcloud HSS ShowRaspServerDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowRaspServerDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_protect_status": 1,
    "enterprise_project_id": "value",
    "keyword": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ShowRaspServerDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].web_midware
    string    web中间件名称
  data_list.[N].jdk_version
    string    jdk版本
  data_list.[N].port_list.[N]
    array<integer>    java应用监听的端口列表
  data_list.[N].pid
    integer    process id
  data_list.[N].cmd_line
    string    启动命令
  data_list.[N].error_info
    string    动态接入报错信息
  data_list.[N].start_time
    string    应用启动时间，毫秒级时间戳(ms)
  data_list.[N].app_protect_status
    integer    java应用防护状态，包含如下4种。
    - 0 ：未防护。
    - 1 ：防护失败。
    - 2 ：手动防护成功。
    - 3 ：自动防护成功
  data_list.[N].chk_feature_name
    string    检测规则标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_protect_status": 2,
      "chk_feature_name": "xx",
      "cmd_line": "/root/secsoter/HSS/jdk-11.0.8/bin/java -Dlog.dir=/root/secsoter/HSS/logs -javaagent:/root/secsoter/HSS/secsoter.jar=socketType=0,socketFile=/root/secsoter/HSS/socket/secsoter.sock,iVersion=V1 -jar rasp-vulns-0.0.1-SNAPSHOT.jar",
      "error_info": "",
      "jdk_version": "11.0.8",
      "pid": 2111724,
      "port_list": [
        10008
      ],
      "start_time": "1735817514000",
      "web_midware": "unknow"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

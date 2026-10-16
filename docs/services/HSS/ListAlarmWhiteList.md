# ListAlarmWhiteList

查询告警白名单列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/white-list/alarm`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --event_type
    optional    integer    query    事件类型，包含如下:
      - 1001：通用恶意软件
      - 1002：病毒
      - 1003：蠕虫
      - 1004：木马
      - 1005：僵尸网络
      - 1006：后门
      - 1010：Rootkit
      - 1011：勒索软件
      - 1012：黑客工具
      - 1015：Webshell
      - 1016：挖矿
      - 1017：反弹Shell
      - 2001：一般漏洞利用
      - 2012：远程代码执行
      - 2047：Redis漏洞利用
      - 2048：Hadoop漏洞利用
      - 2049：MySQL漏洞利用
      - 3002：文件提权
      - 3003：进程提权
      - 3004：关键文件变更
      - 3005：文件/目录变更
      - 3007：进程异常行为
      - 3015：高危命令执行
      - 3018：异常Shell
      - 3027：Crontab可疑任务
      - 3029：系统安全防护被禁用
      - 3030：备份删除
      - 3031：异常注册表操作
      - 3036：容器镜像阻断
      - 4002：暴力破解
      - 4004：异常登录
      - 4006：非法系统账号
      - 4014：用户账号添加
      - 4020：用户密码窃取
      - 6002：端口扫描
      - 6003：主机扫描
      - 13001：Kubernetes事件删除
      - 13002：Pod异常行为
      - 13003：枚举用户信息
      - 13004：绑定集群用户角色
  --hash
    optional    string    query    事件白名单SHA256
  --limit
    optional    integer    query    每页显示个数
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
```

## 请求示例

1. 执行 `hcloud HSS ListAlarmWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAlarmWhiteList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "event_type": 1,
    "hash": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListAlarmWhiteList --cli-profile=profileName --cli-jsonInput=request.json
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
  remain_num
    integer    可继续添加的白名单数量
  limit_num
    integer    白名单数量上限
  event_type_list.[N]
    array<integer>    支持筛选的事件类型
  data_list.[N].enterprise_project_name
    string    企业项目名称
  data_list.[N].hash
    string    **参数解释**:
    事件白名单SHA256
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  data_list.[N].description
    string    **参数解释**:
    描述信息。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  data_list.[N].event_type
    integer    **参数解释**：
    事件类型
    **取值范围**：
      - 1001：通用恶意软件
      - 1002：病毒
      - 1003：蠕虫
      - 1004：木马
      - 1005：僵尸网络
      - 1006：后门
      - 1010：Rootkit
      - 1011：勒索软件
      - 1012：黑客工具
      - 1015：Webshell
      - 1016：挖矿
      - 1017：反弹Shell
      - 2001：一般漏洞利用
      - 2012：远程代码执行
      - 2047：Redis漏洞利用
      - 2048：Hadoop漏洞利用
      - 2049：MySQL漏洞利用
      - 3002：文件提权
      - 3003：进程提权
      - 3004：关键文件变更
      - 3005：文件/目录变更
      - 3007：进程异常行为
      - 3015：高危命令执行
      - 3018：异常Shell
      - 3027：Crontab可疑任务
      - 3029：系统安全防护被禁用
      - 3030：备份删除
      - 3031：异常注册表操作
      - 3036：容器镜像阻断
      - 4002：暴力破解
      - 4004：异常登录
      - 4006：非法系统账号
      - 4014：用户账号添加
      - 4020：用户密码窃取
      - 6002：端口扫描
      - 6003：主机扫描
      - 13001：Kubernetes事件删除
      - 13002：Pod异常行为
      - 13003：枚举用户信息
      - 13004：绑定集群用户角色
  data_list.[N].white_field
    string    加白字段，包含如下:
    - "file/process hash" # 进程/文件hash
    - "file_path" # 文件路径
    - "process_path" # 进程路径
    - "login_ip" # 登录ip
    - "reg_key" #注册表key
    - "process_cmdline" # 进程命令行
    - "username" # 用户名
  data_list.[N].field_value
    string    加白字段值
  data_list.[N].judge_type
    string    通配符，包含如下:
    - "equal" # 相等
    - "contain" # 包含
  data_list.[N].update_time
    integer    事件白名单更新时间，毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "description": "/opt/cloud/3rdComponent/install/jre-8u201/bin/java",
      "enterprise_project_name": "所有项目",
      "event_type": 1001,
      "field_value": "abcd12345612311112212323",
      "hash": "9ab079e5398cba3a368ccffbd478f54c5ec3edadf6284ec049a73c36419f1178",
      "judge_type": "contain",
      "update_time": 1665715677307,
      "white_field": "file_path"
    }
  ],
  "event_type_list": [
    1001
  ],
  "limit_num": 10000,
  "remain_num": 9978,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

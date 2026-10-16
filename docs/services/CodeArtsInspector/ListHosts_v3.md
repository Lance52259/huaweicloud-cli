# ListHosts

获取租户的主机资产列表

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/hostscan/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    optional    string    query    主机组id
  --limit
    optional    integer    query    分页查询，每页显示的条目数量
  --offset
    optional    integer    query    分页查询，偏移量，表示从此偏移量开始查询
```

## 请求示例

```bash
hcloud CodeArtsInspector ListHosts/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].auth_status
    integer    主机授权状态:
    * -1 未知
    * 0 连接成功
    * 1 不可达
    * 2 登录失败
  items.[N].group_id
    string    主机组id
  items.[N].id
    string    主机id
  items.[N].ip
    string    主机ip
  items.[N].jumper_server_id
    string    跳板机id
  items.[N].last_scan_id
    string    最后一次扫描的id
  items.[N].last_scan_info.create_time
    integer    扫描任务创建时间
  items.[N].last_scan_info.enable_weak_passwd
    boolean    弱密码检查
  items.[N].last_scan_info.end_time
    integer    扫描任务结束时间
  items.[N].last_scan_info.progress
    integer    任务进度
  items.[N].last_scan_info.reason
    string    任务描述
  items.[N].last_scan_info.status
    integer    扫描任务状态:
      * 0 运行中
      * 1 已完成
      * 2 手动取消
      * 3 等待中
      * 4 扫描失败
      * 5 等待定时调度
  items.[N].name
    string    主机名
  items.[N].os_type
    string    主机操作系统类型
  items.[N].smb_credential_id
    string    smb_credential_id
  items.[N].ssh_credential_id
    string    ssh授权id
  total
    integer    主机总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "auth_status": 0,
      "group_id": "c322c9acecb244cebf2c5449ba8a1930",
      "id": "9a1cd36501a94a739db18a53ba07e35a",
      "ip": "100.10.10.110",
      "jumper_server_id": "b22f51d539994e76a325d388e51b9783",
      "last_scan_id": "405958a48bc341b2bac4a4352d89e302",
      "last_scan_info": {
        "create_time": 1711333867428,
        "enable_weak_passwd": false,
        "end_time": 1711334075973,
        "progress": 100,
        "reason": "\u003cfont color=\\\"green\\\"\u003e扫描成功, 快去修复已发现的漏洞吧\u003c/font\u003e",
        "status": 1
      },
      "name": "密钥test190",
      "os_type": "linux",
      "smb_credential_id": "",
      "ssh_credential_id": "c8a7b0e4707749dfaaf8764ea827a764"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

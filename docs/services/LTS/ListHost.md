# ListHost

查询主机列表

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/lts/host-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --filter.host_ip_list.[N]
    optional    array<string>    body    主机ID列表。可以根据主机IP列表，进行批量过滤。
  --filter.host_name_list.[N]
    optional    array<string>    body    主机名称列表。可以根据主机名称列表，进行批量过滤。
  --filter.host_status
    optional    string    body    主机状态。可以根据主机状态进行过滤。
    uninstall:未安装
    running:运行
    offline:离线
    error:异常
    plugin error:插件错误
    installing:安装中
    install-fail:安装失败
    upgrading:升级中
    upgrading-transient:升级中
    upgrade failed:升级失败
    upgrade-fail:升级失败
    uninstalling:卸载中
    uninstalling-transient:卸载中
    authentication error:鉴权失败
  --filter.host_version
    optional    string    body    主机版本。可以根据主机版本进行过滤。
  --host_id_list.[N]
    optional    array<string>    body    主机ID列表。可以根据主机ID列表进行批量过滤
```

## 请求示例

1. 执行 `hcloud LTS ListHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filter": {
      "host_ip_list": [
        {}
      ],
      "host_name_list": [
        {}
      ],
      "host_status": "value",
      "host_version": "value"
    },
    "host_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS ListHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"result\":[{\"host_id\":\"dc1dab7e-b045-4e77-bda4-914xxxxxx\",\"host_ip\":\"172.16.xxxx\",\"host_name\":\"ecs-apmtexxxxxx\",\"host_status\":\"xxxxxx\",\"host_type\":\"xxxxx\",\"host_version\":\"5.13.xx.x\",\"update_time\":16372233xxxxx}],\"total\":1}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid host id"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

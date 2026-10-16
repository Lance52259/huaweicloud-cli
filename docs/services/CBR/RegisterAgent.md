# RegisterAgent

注册客户端，安装时候由Agent调用，无需手动注册。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent.agent_id
    required    string    body    客户端ID
  --agent.host_ip
    required    string    body    客户端所在主机的IP
  --agent.host_name
    required    string    body    客户端所在的主机名
  --agent.host_os
    required    string    body    客户端所在主机的操作系统
  --agent.agent_type
    optional    string    body    客户端类型，分本地客户端和云上客户端(cloud/native)
  --agent.agent_version
    optional    string    body    客户端版本
  --agent.host_nickname
    optional    string    body    客户端所在主机的主机别名
```

## 请求示例

1. 执行 `hcloud CBR RegisterAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR RegisterAgent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent": {
      "agent_id": "value",
      "agent_type": "value",
      "agent_version": "value",
      "host_ip": "value",
      "host_name": "value",
      "host_nickname": "value",
      "host_os": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBR RegisterAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agent.created_at
    string    客户端创建时间
  agent.updated_at
    string    客户端更新时间
  agent.agent_id
    string    客户端ID
  agent.agent_version
    string    客户端版本号
  agent.agent_type
    string    客户端类型
  agent.host_name
    string    客户端所在的主机名
  agent.host_nickname
    string    客户端所在的主机昵称
  agent.host_ip
    string    客户端所在主机的IP
  agent.host_os
    string    客户端主机所在的操作系统
  agent.status
    string    客户端状态
  agent.last_active_time
    string    客户端上次激活时间
  agent.paths.[N].id
    string    路径ID
  agent.paths.[N].status
    string    路径状态，有available和remove两种状态
  agent.paths.[N].agent_id
    string    该路径所属于的客户端ID
  agent.paths.[N].dir_path
    string    路径详情
  agent.paths.[N].exclude_paths
    string    排除目录列表，多个路径之间以英文逗号分隔
    > 该特性目前处于公测阶段，部分region可能无法使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent": {
    "agent_id": "489654f2-363b-4ebf-966a-bdf079d97114",
    "agent_type": "native",
    "agent_version": "1.0.0",
    "created_at": "2022-01-30T09:28:09.334153",
    "host_ip": "192.168.10.144",
    "host_name": "ecs-0001",
    "host_nickname": "",
    "host_os": "linux",
    "last_active_time": "2022-01-30T09:28:08.959908",
    "status": "normal",
    "updated_at": "2022-01-30T09:28:09.334153"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

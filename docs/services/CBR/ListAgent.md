# ListAgent

查询客户端列表

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_id
    optional    array<string>    query    客户端ID
  --limit
    optional    string    query    每页显示条目数，正整数
  --offset
    optional    integer    query    偏移值,正整数
  --status
    optional    string    query    状态
```

## 请求示例

1. 执行 `hcloud CBR ListAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ListAgent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_id": [
      "value1"
    ],
    "limit": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud CBR ListAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agents.[N].created_at
    string    客户端创建时间
  agents.[N].updated_at
    string    客户端更新时间
  agents.[N].agent_id
    string    客户端ID
  agents.[N].agent_version
    string    客户端版本号
  agents.[N].agent_type
    string    客户端类型
  agents.[N].host_name
    string    客户端所在的主机名
  agents.[N].host_nickname
    string    客户端所在的主机昵称
  agents.[N].host_ip
    string    客户端所在主机的IP
  agents.[N].host_os
    string    客户端主机所在的操作系统
  agents.[N].status
    string    客户端状态
  agents.[N].last_active_time
    string    客户端上次激活时间
  agents.[N].paths.[N].id
    string    路径ID
  agents.[N].paths.[N].status
    string    路径状态，有available和remove两种状态
  agents.[N].paths.[N].agent_id
    string    该路径所属于的客户端ID
  agents.[N].paths.[N].dir_path
    string    路径详情
  agents.[N].paths.[N].exclude_paths
    string    排除目录列表，多个路径之间以英文逗号分隔
    > 该特性目前处于公测阶段，部分region可能无法使用。
  count
    integer    客户端个数
  limit
    integer    每页显示的条目数量
  offset
    integer    偏移量，表示从此偏移量开始查询
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agents": [
    {
      "agent_id": "489654f2-363b-4ebf-966a-bdf079d97114",
      "created_at": "2022-01-30T09:28:09.334153",
      "host_ip": "18.9.158.36",
      "host_name": "eBackup",
      "last_active_time": "2022-01-30T09:28:08.959908",
      "paths": null,
      "status": "normal",
      "updated_at": null
    },
    {
      "agent_id": "fb711278-e872-4224-b442-8dafc36a543d",
      "created_at": "2022-01-14T06:47:17.524133",
      "host_ip": "10.10.0.1",
      "host_name": "ecs-00001",
      "last_active_time": "2022-01-28T05:01:32.000000",
      "paths": [
        {
          "agent_id": "fb711278-e872-4224-b442-8dafc36a543d",
          "dir_path": "/home/hcp",
          "id": "6c3d1ed6-b7d7-4e27-94ee-321431e84c5c",
          "status": "available"
        },
        {
          "agent_id": "fb711278-e872-4224-b442-8dafc36a543d",
          "dir_path": "/opt/workspace",
          "id": "e2af0fdd-9644-4db8-986e-5a6a2395c390",
          "status": "available"
        }
      ],
      "status": "normal",
      "updated_at": "2022-01-28T05:01:32.738510"
    }
  ],
  "count": 2,
  "limit": 1000,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

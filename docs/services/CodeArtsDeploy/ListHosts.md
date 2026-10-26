# ListHosts

根据主机集群id查询指定主机集群下的主机列表。该接口于2024年09月30日后不再维护，推荐使用新版ListNewHosts接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/host-groups/{{group_id}}/hosts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    主机集群id
  --as_proxy
    optional    boolean    query    是否为代理机
  --limit
    optional    integer    query    每页显示的条目数量，默认为1000
  --name
    optional    string    query    主机名，可输入中英文，数字和符号(-_.)
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
  --sort_dir
    optional    string    query    排序方式,默认为：DESC。DESC：降序排序。ASC：升序排序
  --sort_key
    optional    string    query    排序字段，支持：AS_PROXY|HOST_NAME|OS|OWNER_NAME|as_proxy|host_name|os|owner_name|nickName。不填默认为：as_proxy
  --with_auth
    optional    boolean    query    返回结果是否加密
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy ListHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListHosts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "as_proxy": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "with_auth": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy ListHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    主机数量
  group_name
    string    主机集群名称
  hosts.[N]
    array<string>    主机信息详情
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_name": "test",
  "hosts": [
    {
      "as_proxy": false,
      "authorization": {
        "password": null,
        "private_key": null,
        "trusted_type": 0,
        "username": "root"
      },
      "connection_result": "连接成功",
      "connection_status": "success",
      "create_time": "2021-04-15 11:01:51",
      "group_id": "ab7647b0863c4e969c8949d38d591339",
      "group_name": null,
      "host_id": "2cc913cc9a494f09b7320801ebacad02",
      "host_name": "100.101.28.203",
      "install_icagent": false,
      "ip": "100.101.28.203",
      "lastest_connection_time": "2021-04-15 11:02:00",
      "nick_name": "AB边账号",
      "os": "linux",
      "owner_id": "6baa7454109d47c192f22078fe6cda20",
      "owner_name": "devcloud_devcloud_l00490255_01",
      "permission": {
        "can_add_host": true,
        "can_connection_test": true,
        "can_delete": true,
        "can_edit": true,
        "can_view": true
      },
      "port": 22,
      "project_id": "6039d4480efc4dddb178abff98719913",
      "project_name": null,
      "proxy_host": null,
      "proxy_host_id": null,
      "update_time": "2021-04-21 15:04:24",
      "updator_id": "6baa7454109d47c192f22078fe6cda20",
      "updator_name": "devcloud_devcloud_l00490255_01"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

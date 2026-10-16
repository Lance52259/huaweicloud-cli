# QueryTemplateList

查询弹性云服务器镜像列表，支持根据名称，操作系统类型等进行过滤。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcecs/templates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    query    云资源池ID。
  --arch
    optional    string    query    架构类型。
  --id
    optional    string    query    镜像id。
  --limit
    optional    integer    query    每页显示的条目数量，有效值为大于0的非负整型数。
  --name
    optional    string    query    镜像名称。
  --os_type
    optional    string    query    操作系统类型。
  --start
    optional    integer    query    查询弹性云服务器镜像列表的起始序号，有效值为非负整型数。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS QueryTemplateList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS QueryTemplateList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "arch": "value",
    "cloud_infra_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "os_type": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS QueryTemplateList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templates": [
    {
      "arch": "x86",
      "cpu_info": {
        "cpuHotPlug": 0,
        "limit": 0,
        "quantity": 2,
        "reservation": 0,
        "weight": 0
      },
      "description": "",
      "diskdetail": [
        {
          "alloc_type": "1",
          "description": null,
          "indep_disk": null,
          "media_type": null,
          "name": "i-000001AF-vda",
          "quantity": 8,
          "storage_name": null
        }
      ],
      "id": "i-000001AF",
      "memory_info": {
        "limit": 0,
        "memHotPlug": 0,
        "quantity": 4096,
        "reservation": 0,
        "weight": 0
      },
      "name": "EulerOS2.5",
      "os_option": {
        "customized_os_name": null,
        "host_name": null,
        "os_type": null,
        "os_version": null,
        "os_version_desc": null,
        "os_version_num": 0,
        "password": null,
        "support_cpuHotPlug": true,
        "support_customized_name": false,
        "support_memHotPlug": true
      },
      "os_type": "Other",
      "os_version": "other(64 bit) 64bit",
      "type": "public"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。

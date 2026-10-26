# QueryTemplateList

查询弹性云服务器镜像列表，支持根据名称，操作系统类型等进行过滤。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcecs/templates`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS QueryTemplateList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS QueryTemplateList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS QueryTemplateList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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

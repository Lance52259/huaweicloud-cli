# ListTerminalsBindingDesktops

查询终端与桌面绑定配置列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/terminals/binding-desktops`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    数量。
  --offset
    required    integer    query    起始数。
  --computer_name
    optional    string    query    桌面名。
  --computer_names
    optional    array<string>    query    桌面名列表。
  --count_only
    optional    boolean    query    是否只查询结果总条数。
  --mac
    optional    string    query    mac地址。
  --mac_list
    optional    array<string>    query    mac地址列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListTerminalsBindingDesktops --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListTerminalsBindingDesktops --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "computer_names": [
      "value1"
    ],
    "count_only": true,
    "limit": 1,
    "mac": "value",
    "mac_list": [
      "value1"
    ],
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListTerminalsBindingDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bind_list.[N].id
    string    MAC绑定策略ID。
  bind_list.[N].mac
    string    终端MAC地址。
  bind_list.[N].desktop_name
    string    虚拟机名称。
  bind_list.[N].description
    string    描述。
  total_num
    integer    返回结果总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bind_list": [
    {
      "description": "test",
      "desktop_name": "test01",
      "id": "8ac225c2781edb0d01781edde3f4xxxx",
      "mac": "AA-BB-CC-DD-EE-FF"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# UpdateNatMappingConfigs

修改租户的NAT映射配置项。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/nat-mapping-configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --nat_on
    optional    boolean    body    是否开启nat映射。
  --nat_vag_maps.[N].access_filter_type
    optional    integer    body    是否支持标签、企业项目管理。0表示不开启，1表示开启。
  --nat_vag_maps.[N].assist_auth_enabled
    optional    boolean    body    地址映射的辅助认证的开关
  --nat_vag_maps.[N].enterprise_project_id
    optional    string    body    企业项目ID。
  --nat_vag_maps.[N].nat_ip
    optional    string    body    nat Ip。
  --nat_vag_maps.[N].nat_map_type
    optional    string    body    NAT映射类型。
    - PORT:端口映射.
    - HOST:地址映射,最多支持配置10个地址.
  --nat_vag_maps.[N].nat_map_value
    optional    string    body    nat_map_type为PORT时表示端口,取值9443/9445.
    nat_map_type为HOST时表示接入地址.
  --nat_vag_maps.[N].nat_port
    optional    string    body    nat端口,取值范围0-65535。
  --nat_vag_maps.[N].tags.[N].key
    optional    string    body    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  --nat_vag_maps.[N].tags.[N].value
    optional    string    body    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  --nat_vag_maps.[N].vag_ip
    optional    string    body    vag Ip。
  --site_id
    optional    string    body    站点ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateNatMappingConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateNatMappingConfigs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "nat_on": true,
    "nat_vag_maps": [
      {
        "access_filter_type": 0,
        "assist_auth_enabled": true,
        "enterprise_project_id": "string",
        "nat_ip": "string",
        "nat_map_type": "PORT",
        "nat_map_value": "string",
        "nat_port": "string",
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "vag_ip": "string"
      }
    ],
    "site_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateNatMappingConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

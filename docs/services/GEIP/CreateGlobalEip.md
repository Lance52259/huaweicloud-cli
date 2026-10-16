# CreateGlobalEip

创建全域弹性公网IP

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eips`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --global_eip.access_site
    required    string    body    接入点信息
  --global_eip.geip_pool_name
    required    string    body    全域弹性公网IP池子名称
  --dry_run
    optional    boolean    body    -
  --global_eip.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --global_eip.enterprise_project_id
    optional    string    body    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  --global_eip.internet_bandwidth_id
    optional    string    body    全域公网带宽的ID
  --global_eip.name
    optional    string    body    - 功能说明：全域弹性公网IP段名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --global_eip.tags.[N].key
    optional    string    body    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  --global_eip.tags.[N].value
    optional    string    body    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
```

## 请求示例

1. 执行 `hcloud GEIP CreateGlobalEip --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP CreateGlobalEip --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "global_eip": {
      "access_site": "value",
      "description": "value",
      "enterprise_project_id": "value",
      "geip_pool_name": "value",
      "internet_bandwidth_id": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud GEIP CreateGlobalEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "global_eip": {
    "id": "16392308-2b92-4c2c-8935-296e5dfbe487",
    "name": "geip-981f"
  },
  "job_id": "1318b3c3-75a1-46e7-845f-0562d07de7e0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

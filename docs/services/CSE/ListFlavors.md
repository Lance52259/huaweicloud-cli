# ListFlavors

查询微服务引擎的规格列表。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/enginemgr/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --spec_type
    optional    string    query    微服务引擎应用部署类型，查询ServiceComb引擎专享版需要将该值设置为CSE2，查询注册配置中心需要将该值设置为Nacos2，查询网关需要将该值设置为MicroGateway。
```

## 请求示例

```bash
hcloud CSE ListFlavors --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    微服务引擎规格总个数
  data.[N].flavor
    string    微服务引擎规格
  data.[N].description
    string    微服务引擎规格描述
  data.[N].spec.availableCpuMemory
    string    CPU及内存规格。
  data.[N].spec.linear
    string    是否为线性规格。
  data.[N].spec.availablePrefix
    string    可用节点规格类型前缀。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "description": "string",
      "flavor": "cse.s1.small2"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

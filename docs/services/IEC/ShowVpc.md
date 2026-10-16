# ShowVpc

根据虚拟私有云ID，获取虚拟私有云的详情。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/vpcs/{{vpc_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vpc_id
    required    string    path    虚拟私有云ID。
```

## 请求示例

```bash
hcloud IEC ShowVpc --cli-profile=profileName --vpc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpc.id
    string    虚拟私有云的ID。
  vpc.name
    string    虚拟私有云名称
    
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
    
    约束：同一个帐号下的名称不能重复
  vpc.cidr
    string    虚拟私有云下可用子网的范围
    
    取值范围：
    10.0.0.0/8~24
    172.16.0.0/12~24
    192.168.0.0/16~24
    
    约束：必须是cidr格式，例如:192.168.0.0/16
  vpc.mode
    string    虚拟私有云的模式。
  vpc.subnet_num
    integer    子网的数目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vpc": {
    "cidr": "192.168.2.0/21",
    "id": "ab96424b-aba2-4b08-b534-25e2dbd89519",
    "mode": "SYSTEM",
    "name": "dc_vpc_001",
    "subnet_num": 4
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

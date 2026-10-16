# ShowStatisticInterface

获取CPCS中接口调用统计信息

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/interface/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm
    optional    string    query    算法，有：“sm2”,"rsa"
  --algorithm_type
    optional    string    query    算法类型，0：国密算法，1：国际算法
  --app_id
    optional    string    query    应用id，默认为空，默认查询所有app
  --certificate_type
    optional    string    query    证书类型，0：根证书，1：业务证书
  --cluster_id
    optional    string    query    集群id，默认为空，默认查询所有集群
  --filter
    optional    string    query    统计值，默认为min:最小值
  --from
    optional    integer    query    查询的初始时间戳，毫秒级时间戳，默认查询前三天
  --period
    optional    integer    query    统计周期，默认为1，五分钟为一个周期
  --server_type
    optional    string    query    密码服务类型
  --to
    optional    integer    query    查询的终止时间戳，毫秒级时间戳，默认查询到当前时间
```

## 请求示例

1. 执行 `hcloud CPCS ShowStatisticInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowStatisticInterface --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm": "value",
    "algorithm_type": "value",
    "app_id": "value",
    "certificate_type": "value",
    "cluster_id": "value",
    "filter": "value",
    "from": 1,
    "period": 1,
    "server_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CPCS ShowStatisticInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_name
    string    资源名称
  metrics.[N].pkiDigestBusiStatistic
    number    杂凑
  metrics.[N].pkiDecryptBusiStatistic
    number    解密
  metrics.[N].pkiGenerateKeyBusiStatistic
    number    生成密钥
  metrics.[N].pkiVerifyBusiStatistic
    number    验章次数
  metrics.[N].pkiEncryptBusiStatistic
    number    加密
  metrics.[N].tsaVerifyBusiStatistic
    number    验证次数
  metrics.[N].tsaParseBusiStatistic
    number    解析次数
  metrics.[N].svsVerifyBusiStatistic
    number    svs验签
  metrics.[N].pkiRandomBusiStatistic
    number    生成随机
  metrics.[N].timestamp
    integer    统计时间，UNIX时间戳，单位毫秒
  metrics.[N].svsCertBusiStatistic
    number    svs获取证书等相关证书操作
  metrics.[N].svsEncodeBusiStatistic
    number    svs编码
  metrics.[N].tsaApplyBusiStatistic
    number    申请次数
  metrics.[N].svsSignBusiStatistic
    number    svs签名
  metrics.[N].svsDecryptBusiStatistic
    number    svs解密
  metrics.[N].kmsBusiStatistic
    number    调用次数
  metrics.[N].sealVerifyBusiStatistic
    number    验章次数
  metrics.[N].pkiSignBusiStatistic
    number    签名
  metrics.[N].secauthBusiStatistic
    number    口令验证
  metrics.[N].sealSignBusiStatistic
    number    签章次数
  metrics.[N].splitBusiStatistic
    number    签名次数
  metrics.[N].svsRandomBusiStatistic
    number    svs生成随机
  metrics.[N].svsEncryptBusiStatistic
    number    svs加密
  metrics.[N].smsDecBusiStatistic
    number    解密次数
  metrics.[N].svsDigestBusiStatistic
    number    svs杂凑
  metrics.[N].svsDecodeBusiStatistic
    number    svs解码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metric_name": "CCSP接口调用情况",
  "metrics": [
    {
      "kmsBusiStatistic": 0,
      "pkiDecryptBusiStatistic": 0,
      "pkiDigestBusiStatistic": 0,
      "pkiEncryptBusiStatistic": 0,
      "pkiGenerateKeyBusiStatistic": 0,
      "pkiRandomBusiStatistic": 0,
      "pkiSignBusiStatistic": 0,
      "pkiVerifyBusiStatistic": 0,
      "sealSignBusiStatistic": 0,
      "sealVerifyBusiStatistic": 0,
      "secauthBusiStatistic": 0,
      "smsDecBusiStatistic": 0,
      "splitBusiStatistic": 0,
      "svsCertBusiStatistic": 0,
      "svsDecodeBusiStatistic": 0,
      "svsDecryptBusiStatistic": 0,
      "svsDigestBusiStatistic": 0,
      "svsEncodeBusiStatistic": 0,
      "svsEncryptBusiStatistic": 0,
      "svsRandomBusiStatistic": 0,
      "svsSignBusiStatistic": 0,
      "svsVerifyBusiStatistic": 0,
      "timestamp": 1757146827459,
      "tsaApplyBusiStatistic": 0,
      "tsaParseBusiStatistic": 0,
      "tsaVerifyBusiStatistic": 0
    },
    {
      "kmsBusiStatistic": 0,
      "pkiDecryptBusiStatistic": 0,
      "pkiDigestBusiStatistic": 0,
      "pkiEncryptBusiStatistic": 0,
      "pkiGenerateKeyBusiStatistic": 0,
      "pkiRandomBusiStatistic": 0,
      "pkiSignBusiStatistic": 0,
      "pkiVerifyBusiStatistic": 0,
      "sealSignBusiStatistic": 0,
      "sealVerifyBusiStatistic": 0,
      "secauthBusiStatistic": 0,
      "smsDecBusiStatistic": 0,
      "splitBusiStatistic": 0,
      "svsCertBusiStatistic": 0,
      "svsDecodeBusiStatistic": 0,
      "svsDecryptBusiStatistic": 0,
      "svsDigestBusiStatistic": 0,
      "svsEncodeBusiStatistic": 0,
      "svsEncryptBusiStatistic": 0,
      "svsRandomBusiStatistic": 0,
      "svsSignBusiStatistic": 0,
      "svsVerifyBusiStatistic": 0,
      "timestamp": 1757406027459,
      "tsaApplyBusiStatistic": 0,
      "tsaParseBusiStatistic": 0,
      "tsaVerifyBusiStatistic": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

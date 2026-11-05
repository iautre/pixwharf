package cos

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/iautre/pixwharf/internal/pkg/model"
	tcos "github.com/tencentyun/cos-go-sdk-v5"
	qsts "github.com/tencentyun/qcloud-cos-sts-sdk/go"
)

// Driver is the Tencent Cloud COS storage adapter.
type Driver struct {
	client     *tcos.Client
	stsClient  *qsts.Client
	bucketHost string
	model      *model.Driver
}

func NewDriver(m *model.Driver) (*Driver, error) {
	bucketURL, err := bucketURL(m)
	if err != nil {
		return nil, err
	}
	client := tcos.NewClient(&tcos.BaseURL{BucketURL: bucketURL}, &http.Client{
		Transport: &tcos.AuthorizationTransport{
			SecretID:  m.Key,
			SecretKey: m.Secret,
		},
	})
	stsClient := qsts.NewClient(m.Key, m.Secret, nil, stsOptions(m)...)
	return &Driver{
		client:     client,
		stsClient:  stsClient,
		bucketHost: bucketURL.Host,
		model:      m,
	}, nil
}

func (d *Driver) Put(ctx context.Context, path string, file io.Reader) error {
	resp, err := d.client.Object.Put(ctx, path, file, nil)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	return err
}

func (d *Driver) Delete(ctx context.Context, files []string) error {
	for _, file := range files {
		if err := d.Move(ctx, file, "deleted/"+strings.TrimPrefix(file, "/")); err != nil && !tcos.IsNotFoundError(err) {
			return err
		}
	}
	return nil
}

func (d *Driver) Process(ctx context.Context, source, target, style string) (*model.Process, error) {
	rule := strings.TrimSpace(style)
	if rule == "" {
		rule = "imageMogr2/format/webp"
	}
	result, resp, err := d.client.CI.ImageProcess(ctx, source, &tcos.ImageProcessOptions{
		IsPicInfo: 1,
		Rules: []tcos.PicOperationsRules{{
			Bucket: d.model.Bucket,
			FileId: target,
			Rule:   rule,
		}},
	})
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	if len(result.ProcessResults) == 0 {
		return nil, errors.New("COS 图片处理未返回结果")
	}
	return &model.Process{
		Size: int64(result.ProcessResults[0].Size),
		Path: target,
	}, nil
}

func (d *Driver) Exist(ctx context.Context, path string) (bool, error) {
	return d.client.Object.IsExist(ctx, path)
}

func (d *Driver) GetFileInfo(ctx context.Context, path string) (*model.FileInfo, error) {
	resp, err := d.client.Object.Head(ctx, path, nil)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	size, err := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
	if err != nil {
		return nil, err
	}
	return &model.FileInfo{
		Size: size,
		Mime: resp.Header.Get("Content-Type"),
	}, nil
}

func (d *Driver) Move(ctx context.Context, source, target string) error {
	_, resp, err := d.client.Object.Copy(ctx, target, d.bucketHost+"/"+strings.TrimPrefix(source, "/"), nil)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return err
	}
	resp, err = d.client.Object.Delete(ctx, source)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	return err
}

func (d *Driver) GetSTS(ctx context.Context) (*model.STS, error) {
	duration := int64(1800)
	if d.model.AssumeRole != nil && d.model.AssumeRole.DurationSeconds != nil && *d.model.AssumeRole.DurationSeconds > 0 {
		duration = *d.model.AssumeRole.DurationSeconds
	}
	prefix := d.uploadPrefix()
	resource := fmt.Sprintf("qcs::cos:%s:uid/%s:%s/%s*", d.model.Region, d.appID(), d.model.Bucket, prefix)
	opt := &qsts.CredentialOptions{
		Region:          d.model.Region,
		DurationSeconds: duration,
		Policy: &qsts.CredentialPolicy{
			Version: "2.0",
			Statement: []qsts.CredentialPolicyStatement{{
				Effect: "allow",
				Action: []string{
					"name/cos:PutObject",
					"name/cos:PostObject",
					"name/cos:InitiateMultipartUpload",
					"name/cos:ListMultipartUploads",
					"name/cos:ListParts",
					"name/cos:UploadPart",
					"name/cos:CompleteMultipartUpload",
					"name/cos:AbortMultipartUpload",
					"name/cos:GetObject",
					"name/cos:HeadObject",
					"name/cos:DeleteObject",
				},
				Resource: []string{resource},
			}},
		},
	}
	var (
		res *qsts.CredentialResult
		err error
	)
	if d.model.AssumeRole != nil && d.model.AssumeRole.RoleArn != nil && *d.model.AssumeRole.RoleArn != "" {
		opt.RoleArn = *d.model.AssumeRole.RoleArn
		if d.model.AssumeRole.RoleSessionName != nil {
			opt.RoleSessionName = *d.model.AssumeRole.RoleSessionName
		}
		if opt.RoleSessionName == "" {
			opt.RoleSessionName = "pixwharf-session"
		}
		res, err = d.stsClient.GetRoleCredential(opt)
	} else {
		res, err = d.stsClient.GetCredential(opt)
	}
	if err != nil {
		return nil, err
	}
	if res == nil || res.Credentials == nil {
		return nil, errors.New("COS STS 未返回临时凭证")
	}
	return &model.STS{
		AccessKeyId:     res.Credentials.TmpSecretID,
		AccessKeySecret: res.Credentials.TmpSecretKey,
		StsToken:        res.Credentials.SessionToken,
		TmpSecretId:     res.Credentials.TmpSecretID,
		TmpSecretKey:    res.Credentials.TmpSecretKey,
		SessionToken:    res.Credentials.SessionToken,
		StartTime:       int64(res.StartTime),
		ExpiredTime:     int64(res.ExpiredTime),
		Bucket:          d.model.Bucket,
	}, nil
}

func (d *Driver) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	resp, err := d.client.Object.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func bucketURL(m *model.Driver) (*url.URL, error) {
	if strings.TrimSpace(m.Endpoint) != "" {
		return url.Parse(m.Endpoint)
	}
	return tcos.NewBucketURL(m.Bucket, m.Region, true)
}

func stsOptions(m *model.Driver) []qsts.ClientOption {
	if strings.TrimSpace(m.STSEndpoint) == "" {
		return nil
	}
	u, err := url.Parse(m.STSEndpoint)
	if err != nil || u.Host == "" {
		return []qsts.ClientOption{qsts.Host(m.STSEndpoint)}
	}
	return []qsts.ClientOption{qsts.Host(u.Host), qsts.Scheme(u.Scheme)}
}

func (d *Driver) uploadPrefix() string {
	if d.model.AssumeRole != nil && d.model.AssumeRole.Dir != nil && strings.TrimSpace(*d.model.AssumeRole.Dir) != "" {
		return strings.TrimPrefix(*d.model.AssumeRole.Dir, "/")
	}
	return strings.TrimPrefix(d.model.Dir, "/")
}

func (d *Driver) appID() string {
	parts := strings.Split(d.model.Bucket, "-")
	if len(parts) == 0 {
		return "*"
	}
	appID := parts[len(parts)-1]
	if appID == "" {
		return "*"
	}
	return appID
}

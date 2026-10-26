package mailer

import (
	"html"
	"strings"
	"time"
)

func TeamInviteMail(name, ownerName string, businesses []string, loginURL string) string {
	list := make([]string, 0, len(businesses))
	for _, b := range businesses {
		list = append(list, "<li>"+html.EscapeString(b)+"</li>")
	}

	content := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>You were added to a team</title>
</head>
<body style="margin:0;padding:0;background-color:#f4f7fe;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'Helvetica Neue',sans-serif;">
    <div style="max-width:600px;margin:0 auto;background:#ffffff;">
        <div style="background:linear-gradient(135deg,#667eea 0%,#764ba2 100%);padding:40px 30px;text-align:center;">
            <h1 style="color:#ffffff;margin:0;font-size:26px;font-weight:700;">You've been added to a team</h1>
        </div>
        <div style="padding:36px 30px;color:#333333;line-height:1.6;">
            <p>Hi ${name},</p>
            <p><strong>${owner}</strong> added you as a team member on BizPaperTrail. You can create invoices and receipts for:</p>
            <ul>${businesses}</ul>
            <p>Sign in with this email address and the temporary password ${owner} gave you. You will be asked to confirm your email and choose your own password the first time.</p>
            <p style="text-align:center;margin:30px 0;">
                <a href="${loginURL}" style="background:#4f46e5;color:#ffffff;text-decoration:none;padding:14px 28px;border-radius:10px;font-weight:600;display:inline-block;">Sign in</a>
            </p>
            <p style="font-size:13px;color:#6b7280;">If you were not expecting this, you can ignore this email. Nothing happens until you sign in.</p>
            <p>Best regards,<br><strong>The BizPaperTrail Team</strong></p>
        </div>
        <div style="padding:20px 30px;text-align:center;font-size:12px;color:#9ca3af;">&copy; ${CURDATE()} BizPaperTrail. All rights reserved.</div>
    </div>
</body>
</html>`

	content = strings.ReplaceAll(content, "${name}", html.EscapeString(name))
	content = strings.ReplaceAll(content, "${owner}", html.EscapeString(ownerName))
	content = strings.ReplaceAll(content, "${businesses}", strings.Join(list, ""))
	content = strings.ReplaceAll(content, "${loginURL}", html.EscapeString(loginURL))
	content = strings.ReplaceAll(content, "${CURDATE()}", time.Now().Format("2006"))
	return content
}

import React, { type ReactElement } from "react";
import { toastBus } from "./toaster";

function Login(): ReactElement {
	const [password, setPassword] = React.useState("");

	function handleSubmit(evt: React.SubmitEvent): void {
		evt.preventDefault();

		fetch("/api/login", {
			method: "POST",
			headers: {
				"Content-Type": "application/json",
			},
			body: JSON.stringify({ password }),
		})
			.then((res) => {
				if (res.ok) {
					window.location.assign("/edit");
				} else {
					toastBus.emit({ sentiment: "error", text: "Incorrect password" });
				}
			})
			.catch((err) => {
				console.log(err);
				toastBus.emit({ sentiment: "error", text: "Error logging in" });
			});
	}

	return (
		<div className="editor-wrapper">
			<h1>Atlas - Login</h1>
			<form onSubmit={handleSubmit}>
				<input type="password" placeholder="Password" value={password} onChange={(evt) => setPassword(evt.target.value)} />
				<button type="submit">Log in</button>
			</form>
		</div>
	);
}

export { Login };

#!/usr/bin/env node
import React from 'react';
import { render } from 'ink';
import meow from 'meow';
import App from './app';

const cli = meow(
	`
		Usage
		  $ my-app

		Options
			--name  Your name

		Examples
		  $ my-app --name=Jane
		  Hello, Jane
	`,
	{
		importMeta: import.meta,
	},
);

render(<App name={cli.flags.name as string | undefined} />);

